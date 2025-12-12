#include <bpf/bpf.h>
#include <bpf/libbpf.h>

#include "pfcp/pfcp_pdr.h"
#include "pfcp/pfcp_far.h"
#include "ie/outer_header_removal.h"
#include "ie/destination_interface.h"
#include "upf_check_rules.h"
#include "utils/sem.h"

struct ip_pair {
	__u32 ue_ip;
	__u32 dn_ip;
};

int find_map_fd(struct bpf_object *bpf_obj, const char *mapname);

char *readFile(char *filename){
    char *text;
    FILE *pf = fopen(filename,"r");
    fseek(pf, 0, SEEK_END);
    long ISize = ftell(pf);
    text = (char *)malloc(ISize+1);
    rewind(pf);
    fread(text, sizeof(char), ISize, pf);
    text[ISize] = '\0';
    fclose(pf);
    return text;
}

int stoi_IPV4(char *ip){
    int num1 = atoi(strsep(&ip, "."));
    int num2 = atoi(strsep(&ip, "."));
    int num3 = atoi(strsep(&ip, "."));
    int num4 = atoi(strsep(&ip, "."));
    return num1*16777216 + num2*65536 + num3*256 + num4;
}

int get_map_size(int map_fd) {
    __u32 key, next_key;
    int size = 0;
    int ret = bpf_map_get_next_key(map_fd, NULL, &key);
    while (ret == 0) {
        size++;
        ret = bpf_map_get_next_key(map_fd, &key, &next_key);
        key = next_key;
    }
    return size;
}

void check_rules(struct bpf_object *bpf_obj, int sem_id, void *addr){
    printf("%d\n",sem_id);
    sem_p(sem_id);
    static long timestamp = 0;

    /* 读取文件所有内容到内存 */
    /*char *text;
    FILE *pf = fopen("rules", "r");
    fseek(pf, 0, SEEK_END);
    long ISize = ftell(pf);
    text = (char *)malloc(ISize+1);
    rewind(pf);
    fread(text, sizeof(char), ISize, pf);
    text[ISize] = '\0';*/
    char *text = (char*)addr;
    // printf("%s\n",text);

    /* 解析JSON字符串内容 */
    cJSON * cjson = cJSON_Parse(text);
    if(cjson==NULL) {
        printf("cjson error...\n");
        sem_v(sem_id);
        return;
    }

    /* 读取时间戳 */
    long newtimestamp = (long)cJSON_GetObjectItem(cjson, "Timestamp")->valuedouble;
    if(newtimestamp == timestamp) {
        sem_v(sem_id);
        return;
    }
    timestamp = newtimestamp;

    /* 解析PDR */
    int ueip_pdr_map_fd = find_map_fd(bpf_obj, "m_ueip_pdr");
    if (ueip_pdr_map_fd < 0) {
        printf("FAILURE: create fake pdr\n");
        sem_v(sem_id);
        return;
    }
    int teid_pdr_map_fd = find_map_fd(bpf_obj, "m_teid_pdr");
    if (teid_pdr_map_fd < 0) {
        printf("FAILURE: can't find m_teid_pdr\n");
        sem_v(sem_id);
        return;
    }

    int dnip_pdr_map_fd = find_map_fd(bpf_obj, "m_dnip_pdr");
    if (dnip_pdr_map_fd < 0) {
        printf("FAILURE: can't find m_dnip_pdr\n");
        sem_v(sem_id);
        return;
    }

    pfcp_pdr_t_ pdr;
    cJSON *PDRS = cJSON_GetObjectItem(cjson, "Pdrs");
	int PDRS_size = cJSON_GetArraySize(PDRS);
	cJSON *PDR_item = PDRS->child;	
	int i = 0;
	for(; i<PDRS_size; i++){

		int far_id = cJSON_GetObjectItem(PDR_item, "far_id")->valueint;
        pdr.far_id.far_id = far_id;

        int outer_header_removal_desc = cJSON_GetObjectItem(PDR_item, "outer_header_removal_desc")->valueint;
        pdr.outer_header_removal.outer_header_removal_description = outer_header_removal_desc;

        cJSON* PDI = cJSON_GetObjectItem(PDR_item, "pdi");
        int source_interface = cJSON_GetObjectItem(PDI, "source_interface")->valueint;
        pdr.pdi.source_interface.interface_value = source_interface;

        teid_t_ teid = cJSON_GetObjectItem(PDI, "fteid")->valueint;
        pdr.pdi.fteid.teid = teid;

        char *ue_ip = cJSON_GetObjectItem(PDR_item, "ue_ip")->valuestring;
        __u32 dest_ip = htonl(stoi_IPV4(ue_ip));
        pdr.pdi.ue_ip_address.ipv4_address = dest_ip;

        char *dn_ip = cJSON_GetObjectItem(PDR_item, "network_instance")->valuestring;
        __u32 dn_ip_addr = htonl(stoi_IPV4(dn_ip));
        strncpy(pdr.pdi.network_instance.network_instance, dn_ip, NETWORK_INSTANCE_MAX_SIZE - 1);

        if (teid != 0 && teid != 3) {
            int err = bpf_map_update_elem(teid_pdr_map_fd, &teid, &pdr, BPF_ANY);
            if (err != 0) fprintf(stderr, "Fail create pdr\n");
            else printf("Success create pdr with teid: 0x%x\n", teid);
        } else if (teid == 0) {
            struct ip_pair ip_key = {dest_ip, dn_ip_addr};
            int err = bpf_map_update_elem(ueip_pdr_map_fd, &ip_key, &pdr, BPF_ANY);
            if (err != 0) fprintf(stderr, "Fail create pdr\n");
            // else printf("Success create pdr with ip_pair: ue_up = 0x%x, dn_ip = 0x%x\n", dest_ip, dn_ip_addr);
        } else {
            int err = bpf_map_update_elem(dnip_pdr_map_fd, &dest_ip, &pdr, BPF_ANY);
            if (err != 0) fprintf(stderr, "Fail create pdr\n");
        }

		PDR_item = PDR_item->next;
	}

    printf("after cJSON pdr\n");

    /* 解析FAR */
    int far_map_fd = find_map_fd(bpf_obj, "my_fars");
    if (far_map_fd < 0) {
        printf("FAILURE: create fake pdr\n");
        sem_v(sem_id);
        return;
    }
    pfcp_far_t_ far;
    cJSON *FARS = cJSON_GetObjectItem(cjson, "Fars");
	int FARS_size = cJSON_GetArraySize(FARS);
	cJSON *FAR_item = FARS->child;	
	for(i = 0; i<FARS_size; i++){
		__u32 far_id = cJSON_GetObjectItem(FAR_item, "id")->valueint;

        int apply_action = cJSON_GetObjectItem(FAR_item, "apply_action")->valueint;
        far.apply_action.forw = apply_action;


        cJSON* FWD_PARAM = cJSON_GetObjectItem(FAR_item, "fwd_param");
        
        int dest_interface = cJSON_GetObjectItem(FWD_PARAM, "dest_interface")->valueint;
        far.forwarding_parameters.destination_interface.interface_value = dest_interface;

        int outer_header_creation_desc = cJSON_GetObjectItem(FWD_PARAM, "outer_header_creation_desc")->valueint;
        far.forwarding_parameters.outer_header_creation.outer_header_creation_description = outer_header_creation_desc;

        char *outer_header_creation_ip4addr_str = cJSON_GetObjectItem(FWD_PARAM, "outer_header_creation_ip4addr")->valuestring;
        int outer_header_creation_ip4addr = htonl(stoi_IPV4(outer_header_creation_ip4addr_str));
        far.forwarding_parameters.outer_header_creation.ipv4_address.s_addr = outer_header_creation_ip4addr;
        
        teid_t_ teid = cJSON_GetObjectItem(FWD_PARAM, "teid")->valueint;
        far.forwarding_parameters.outer_header_creation.teid = teid;
        // if (far_id == 9 || far_id == 3 || far_id == 20) {
        printf("---------------------------------------------------------\n");
        printf("teid: %d\n", teid);
        printf("outer_header_creation_ip4addr: %d\n", outer_header_creation_ip4addr);
        printf("dest_interface: %d\n", dest_interface);
        printf("outer_header_creation_desc: %d\n", outer_header_creation_desc);
        printf("apply_action: %d\n", apply_action);
        printf("far_id: %d\n", far_id);
        // }

        int curr_size = get_map_size(far_map_fd);
        printf("curr_size: %d\n", curr_size);

        int err = bpf_map_update_elem(far_map_fd, &far_id, &far, BPF_ANY);
        if (err != 0)  fprintf(stderr, "Failed to create FAR with id %u (error %d): %s\n", far_id, err, strerror(err));
        // else printf("Success create far with id: %d\n", far_id);

		FAR_item = FAR_item->next;
	}

    /* 清除结构体 */
    cJSON_Delete(cjson);
    sem_v(sem_id);
}
