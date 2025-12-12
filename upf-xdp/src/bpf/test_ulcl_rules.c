#include <stdio.h>

#include <bpf/bpf.h>
#include <bpf/libbpf.h>


#include "pfcp/pfcp_pdr.h"
#include "pfcp/pfcp_far.h"
#include "ie/outer_header_removal.h"
#include "ie/destination_interface.h"

#include "autoarp.h"
#include "cfg.h"

#ifndef SAT5GC_UE_IP
// 60.60.0.10 
#define SAT5GC_UE_IP 0x3c3c000a
#endif

#ifndef SAT5GC_RAN_IP
// 10.200.200.10 veth0
#define SAT5GC_RAN_IP 0x0ac8c80a
#endif

#ifndef SAT5GC_DN_IP
// n6 remote ip 60.60.1.10
#define SAT5GC_DN_IP 0x3c3c010a
#endif

#ifndef VETH4_IP
// n6 remote ip 20.20.20.2 veth4
#define VETH4_IP 0x14141402
#endif

#ifndef VETH8_IP
// n6 remote ip veth8 20.20.0.11
#define VETH8_IP 0x1414000b
#endif

#ifndef VETH6_IP
// n9 remote ip veth6 10.110.110.102
#define VETH6_IP 0x0a6e6e66
#endif

#ifndef VETH10_IP
// n9 remote ip veth10 10.100.100.102
#define VETH10_IP 0x0a646466
#endif

#ifndef PSA1_IP
// PSA1 ip 10.100.100.102 174351462
#define PSA1_IP 0x0a646466
#endif

#ifndef PSA2_IP
// PSA2 ip 10.100.100.104 174351464
#define PSA2_IP 0x0a646468
#endif

static const unsigned char n3localip[4]={10,200,200,101};
static const unsigned char n6localip_1[4]={20,20,20,1};
static const unsigned char n3remoteip[4]={10,200,200,10};
static const unsigned char n6remoteip_1[4]={20,20,20,2};
static const unsigned char n9localip_1[4]={10,100,100,101};
static const unsigned char n9remoteip_1[4]={10,100,100,102};
static const unsigned char n9localip_2[4]={10,110,110,101};
static const unsigned char n9remoteip_2[4]={10,110,110,102};
static const unsigned char n6localip_2[4]={20,20,0,10};
static const unsigned char n6remoteip_2[4]={20,20,0,11};
static const unsigned char n6localip_3[4]={20,20,10,1};
static const unsigned char n6remoteip_3[4]={20,20,10,2};

int find_map_fd(struct bpf_object *bpf_obj, const char *mapname);

/*上行流量*/
/*为ULCL->PSA1创建PDR*/
void ulcl_psa1_pdr(struct bpf_object *bpf_obj) {
    int pdr_map_fd = find_map_fd(bpf_obj, "m_teid_pdr");
    if (pdr_map_fd < 0) {
        printf("FAILURE: create fake pdr ulcl psa1\n");
        return;
    }

    __u32 dest_ip = htonl(VETH4_IP);
    teid_t_ teid = 1;
    pfcp_pdr_t_ pdr;
    pdr.far_id.far_id = 1;
    pdr.outer_header_removal.outer_header_removal_description = NULL;
    pdr.pdi.source_interface.interface_value = INTERFACE_VALUE_ACCESS;
    pdr.pdi.fteid.teid = teid;
    pdr.pdi.ue_ip_address.ipv4_address = dest_ip;

    int err = bpf_map_update_elem(pdr_map_fd, &dest_ip, &pdr, BPF_ANY);
    if(err != 0) {
        printf("FAILURE: update fake pdr ulcl psa1\n");
    } else {
        printf("Success to add pdr for uplink, teid is %x\n", teid);
    }
}

/*为ULCL->PSA2创建PDR*/
void ulcl_psa2_pdr(struct bpf_object *bpf_obj) {
    int pdr_map_fd = find_map_fd(bpf_obj, "m_teid_pdr");
    if (pdr_map_fd < 0) {
        printf("FAILURE: create fake pdr ulcl psa2\n");
        return;
    }

    __u32 dest_ip = htonl(VETH8_IP);
    teid_t_ teid = 2;
    pfcp_pdr_t_ pdr;
    pdr.far_id.far_id = 2;
    pdr.outer_header_removal.outer_header_removal_description = NULL;
    pdr.pdi.source_interface.interface_value = INTERFACE_VALUE_ACCESS;
    pdr.pdi.fteid.teid = teid;
    pdr.pdi.ue_ip_address.ipv4_address = dest_ip;

    int err = bpf_map_update_elem(pdr_map_fd, &dest_ip, &pdr, BPF_ANY);
    if(err != 0) {
        printf("FAILURE: update fake pdr ulcl psa2\n");
    } else {
        printf("Success to add pdr for uplink, teid is %d\n", teid);
    }
}

/*为ULCL->PSA1创建FAR*/
void ulcl_psa1_far(struct bpf_object *bpf_obj) {
    int far_map_fd = find_map_fd(bpf_obj, "m_fars");
    if (far_map_fd < 0) {
        printf("failure: create far ulcl psa1\n");
        return;
    }

    __u32 far_id = 1;
    pfcp_far_t_ far;
    far.apply_action.forw = 1;  // 启用转发动作
    far.forwarding_parameters.destination_interface.interface_value = INTERFACE_VALUE_CORE;  // 目标接口是核心网络
    far.forwarding_parameters.outer_header_creation.outer_header_creation_description = OUTER_HEADER_CREATION_GTPU_UDP_IPV4;
    far.forwarding_parameters.outer_header_creation.teid = 200;  // 假设一个目标TEID值
    far.forwarding_parameters.outer_header_creation.ipv4_address.s_addr = htonl(PSA1_IP);  // PSA1 IP 地址

    int err = bpf_map_update_elem(far_map_fd, &far_id, &far, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to create far\n");
}

/*为ULCL->PSA2创建FAR*/
void ulcl_psa2_far(struct bpf_object *bpf_obj) {
    int far_map_fd = find_map_fd(bpf_obj, "m_fars");
    if (far_map_fd < 0) {
        printf("failure: create far ulcl psa2\n");
        return;
    }

    __u32 far_id = 2;
    pfcp_far_t_ far;
    far.apply_action.forw = 1;  // 启用转发动作
    far.forwarding_parameters.destination_interface.interface_value = INTERFACE_VALUE_CORE;  // 目标接口是核心网络
    far.forwarding_parameters.outer_header_creation.outer_header_creation_description = OUTER_HEADER_CREATION_GTPU_UDP_IPV4;
    far.forwarding_parameters.outer_header_creation.teid = 201;  // 假设一个目标TEID值
    far.forwarding_parameters.outer_header_creation.ipv4_address.s_addr = htonl(PSA2_IP);  // PSA1 IP 地址

    int err = bpf_map_update_elem(far_map_fd, &far_id, &far, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to create far\n");
}

/*下行流量 对于两个PSA发来的数据包 处理方式应该是一样的*/
/*from PSA1 to ULCL*/
void dl_ulcl_pdr(struct bpf_object *bpf_obj) {
    int pdr_map_fd = find_map_fd(bpf_obj, "m_ueip_pdr");
    int pdr_map_fd1 = find_map_fd(bpf_obj, "m_teid_pdr");
    if (pdr_map_fd < 0) {
        printf("FAILURE: create fake pdr psa1 to ulcl\n");
        return;
    }

    __u32 dest_ip = htonl(SAT5GC_UE_IP);
    pfcp_pdr_t_ pdr;
    pdr.far_id.far_id = 3;
    teid_t_ teid = 201;
    pdr.outer_header_removal.outer_header_removal_description = OUTER_HEADER_REMOVAL_UDP_IPV4;
    pdr.pdi.source_interface.interface_value = INTERFACE_VALUE_CORE;
    pdr.pdi.ue_ip_address.ipv4_address = dest_ip;
    pdr.pdi.fteid.teid = teid;
    int err = bpf_map_update_elem(pdr_map_fd, &dest_ip, &pdr, BPF_ANY);
    
    if(err != 0) {
        printf("FAILURE: update fake pdr psa1 ulcl\n");
    } else {
        printf("Success to add pdr for downlink to ue , dest_ip is 0x%x\n", dest_ip);
    }

    err = bpf_map_update_elem(pdr_map_fd1, &teid, &pdr, BPF_ANY);
    
    if(err != 0) {
        printf("FAILURE: update fake pdr psa1 ulcl\n");
    } else {
        printf("Success to add pdr for downlink to teid , teid is 0x%x\n", teid);
    }
}

void dl_ulcl_far(struct bpf_object *bpf_obj) {
    int far_map_fd = find_map_fd(bpf_obj, "m_fars");
    if (far_map_fd < 0) {
        printf("failure: create far psa1 ulcl\n");
        return;
    }

    __u32 far_id = 3;
    pfcp_far_t_ far;
    far.apply_action.forw = 1;  // 启用转发动作
    far.forwarding_parameters.destination_interface.interface_value = INTERFACE_VALUE_ACCESS; 
    far.forwarding_parameters.outer_header_creation.outer_header_creation_description = OUTER_HEADER_CREATION_GTPU_UDP_IPV4;
    far.forwarding_parameters.outer_header_creation.teid = 1;  // 用不着
    far.forwarding_parameters.outer_header_creation.ipv4_address.s_addr = htonl(SAT5GC_RAN_IP);  // RAN IP 地址

    int err = bpf_map_update_elem(far_map_fd, &far_id, &far, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to create far\n");
}

/*下行流量 对于两个PSA发来的数据包 处理方式应该是一样的*/
/*from PSA1 to ULCL*/
void dl_ulcl_pdr2(struct bpf_object *bpf_obj) {
    int pdr_map_fd = find_map_fd(bpf_obj, "m_ueip_pdr");
    int pdr_map_fd1 = find_map_fd(bpf_obj, "m_teid_pdr");
    if (pdr_map_fd < 0) {
        printf("FAILURE: create fake pdr psa1 to ulcl\n");
        return;
    }

    __u32 dest_ip = htonl(SAT5GC_UE_IP);
    pfcp_pdr_t_ pdr;
    pdr.far_id.far_id = 4;
    teid_t_ teid = 203;
    pdr.outer_header_removal.outer_header_removal_description = OUTER_HEADER_REMOVAL_UDP_IPV4;
    pdr.pdi.source_interface.interface_value = INTERFACE_VALUE_CORE;
    pdr.pdi.ue_ip_address.ipv4_address = dest_ip;
    pdr.pdi.fteid.teid = teid;
    int err = bpf_map_update_elem(pdr_map_fd, &dest_ip, &pdr, BPF_ANY);
    
    if(err != 0) {
        printf("FAILURE: update fake pdr psa2 ulcl\n");
    } else {
        // printf("Success to add pdr for downlink to ue , with dest_ip  0x%x\n", dest_ip);
    }

    err = bpf_map_update_elem(pdr_map_fd1, &teid, &pdr, BPF_ANY);
    
    if(err != 0) {
        printf("FAILURE: update fake pdr psa2 ulcl\n");
    } else {
        // printf("Success to add pdr for downlink from psa2 with teid , teid is 0x%x\n", teid);
    }
}

void dl_ulcl_far2(struct bpf_object *bpf_obj) {
    int far_map_fd = find_map_fd(bpf_obj, "m_fars");
    if (far_map_fd < 0) {
        printf("failure: create far psa1 ulcl\n");
        return;
    }

    __u32 far_id = 4;
    pfcp_far_t_ far;
    far.apply_action.forw = 1;  // 启用转发动作
    far.forwarding_parameters.destination_interface.interface_value = INTERFACE_VALUE_ACCESS; 
    far.forwarding_parameters.outer_header_creation.outer_header_creation_description = OUTER_HEADER_CREATION_GTPU_UDP_IPV4;
    far.forwarding_parameters.outer_header_creation.teid = 1;  // 假设一个目标TEID值
    far.forwarding_parameters.outer_header_creation.ipv4_address.s_addr = htonl(SAT5GC_RAN_IP);  // RAN IP 地址

    int err = bpf_map_update_elem(far_map_fd, &far_id, &far, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to create far\n");
}

void ul_pdr(struct bpf_object *bpf_obj) {
    int pdr_map_fd = find_map_fd(bpf_obj, "m_teid_pdr");
    if (pdr_map_fd < 0) {
        printf("FAILURE: create fake pdr ulcl psa1\n");
        return;
    }

    __u32 dest_ip = htonl(VETH12_IP);
    teid_t_ teid = 3;
    pfcp_pdr_t_ pdr;
    pdr.far_id.far_id = 9;
    pdr.outer_header_removal.outer_header_removal_description = OUTER_HEADER_REMOVAL_GTPU_UDP_IPV4;
    pdr.pdi.source_interface.interface_value = INTERFACE_VALUE_ACCESS;
    pdr.pdi.fteid.teid = teid;
    pdr.pdi.ue_ip_address.ipv4_address = dest_ip;

    int err = bpf_map_update_elem(pdr_map_fd, &teid, &pdr, BPF_ANY);
    if(err != 0) {
        printf("FAILURE: update fake pdr ulcl psa1\n");
    } else {
        printf("Success to add pdr for uplink, teid is %x\n", teid);
    }
}

void ul_far(struct bpf_object *bpf_obj) {
    int far_map_fd = find_map_fd(bpf_obj, "m_fars");
    if (far_map_fd < 0) {
        printf("failure: create far ulcl psa1\n");
        return;
    }

    __u32 far_id = 9;
    pfcp_far_t_ far;
    far.apply_action.forw = 1;  // 启用转发动作
    far.forwarding_parameters.destination_interface.interface_value = INTERFACE_VALUE_CORE;  // 目标接口是核心网络
    far.forwarding_parameters.outer_header_creation.outer_header_creation_description = OUTER_HEADER_CREATION_UDP_IPV4;
    far.forwarding_parameters.outer_header_creation.teid = 0;  // 假设一个目标TEID值
    far.forwarding_parameters.outer_header_creation.ipv4_address.s_addr = htonl(VETH12_IP);  // PSA1 IP 地址

    int err = bpf_map_update_elem(far_map_fd, &far_id, &far, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to create far\n");
}

void dl_pdr1(struct bpf_object *bpf_obj) {
    // 按照目的DN IP匹配规则
    int pdr_map_fd = find_map_fd(bpf_obj, "m_ueip_pdr");
    int pdr_map_fd1 = find_map_fd(bpf_obj, "m_teid_pdr");
    if (pdr_map_fd < 0) {
        printf("FAILURE: create fake pdr psa1 to ulcl\n");
        return;
    }

    __u32 dest_ip = htonl(VETH12_IP);
    pfcp_pdr_t_ pdr;
    pdr.far_id.far_id = 10;
    teid_t_ teid = 0;
    pdr.outer_header_removal.outer_header_removal_description = OUTER_HEADER_REMOVAL_UDP_IPV4;
    pdr.pdi.source_interface.interface_value = INTERFACE_VALUE_CORE;
    pdr.pdi.ue_ip_address.ipv4_address = dest_ip;
    pdr.pdi.fteid.teid = teid;
    strcpy(pdr.pdi.network_instance.network_instance, "DN1");
    int err = bpf_map_update_elem(pdr_map_fd, &dest_ip, &pdr, BPF_ANY);
    
    if(err != 0) {
        printf("FAILURE: update fake pdr psa2 ulcl\n");
    } else {
        printf("Success to add pdr for downlink to ue , with dest_ip  0x%x\n", dest_ip);
    }

    err = bpf_map_update_elem(pdr_map_fd1, &teid, &pdr, BPF_ANY);
    
    if(err != 0) {
        printf("FAILURE: update fake pdr psa2 ulcl\n");
    } else {
        printf("Success to add pdr for downlink from psa2 with teid , teid is 0x%x\n", teid);
    }
}

void dl_far1(struct bpf_object *bpf_obj) {
    int far_map_fd = find_map_fd(bpf_obj, "m_fars");
    if (far_map_fd < 0) {
        printf("failure: create far for non ulcl\n");
        return;
    }

    __u32 far_id = 10;
    pfcp_far_t_ far;
    far.apply_action.forw = 1;  // 启用转发动作
    far.forwarding_parameters.destination_interface.interface_value = INTERFACE_VALUE_ACCESS; 
    far.forwarding_parameters.outer_header_creation.outer_header_creation_description = OUTER_HEADER_CREATION_GTPU_UDP_IPV4;
    far.forwarding_parameters.outer_header_creation.teid = 1;
    far.forwarding_parameters.outer_header_creation.ipv4_address.s_addr = htonl(SAT5GC_RAN_IP);  // RAN IP 地址

    int err = bpf_map_update_elem(far_map_fd, &far_id, &far, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to create far\n");
}

/* 在 ARP 表中创建测试条目 */
void create_test_arp_ulcl(struct bpf_object *bpf_obj) {
    // printf("finding arp map...\n");
    mac_wrapper mp;
    int arp_map_fd = find_map_fd(bpf_obj, "m_arp_table");
    if (arp_map_fd < 0) {
        printf("fail to find arp_map_fd\n");
        return;
    }

    // printf("geting mac...\n");
    mp = getMac("veth1",n3localip,n3remoteip);
    __u32 dest_ip = htonl(SAT5GC_RAN_IP);    // key 10.200.200.10
    printf("dest ip is 0x%x , updating map...\n", dest_ip);
    int err = bpf_map_update_elem(arp_map_fd, &dest_ip, &mp.macaddr, BPF_ANY);
    if (err != 0) fprintf(stderr, "Fail create arp\n");
    // else printf("Success: create arp map for 0x%x\n", dest_ip);

    mp = getMac("veth9",n9localip_1,n9remoteip_1);
    dest_ip = htonl(VETH10_IP); // n9 remote ip 1
    printf("dest ip is 0x%x, updating map...\n", dest_ip);
    err = bpf_map_update_elem(arp_map_fd, &dest_ip, &mp.macaddr, BPF_ANY);
    if (err != 0) fprintf(stderr, "Fail create arp\n");
    // else printf("Success: create arp map for 0x%x\n", dest_ip);

    mp = getMac("veth5",n9localip_2,n9remoteip_2);
    dest_ip = htonl(VETH6_IP); // n9 remote ip 2
    printf("dest ip is 0x%x, updating map...\n", dest_ip);
    err = bpf_map_update_elem(arp_map_fd, &dest_ip, &mp.macaddr, BPF_ANY);
    if (err != 0) fprintf(stderr, "Fail create arp\n");
    // else printf("Success: create arp map for 0x%x\n", dest_ip);

    mp = getMac("veth11",n6localip_3,n6remoteip_3);
    dest_ip = htonl(VETH12_IP); 
    printf("dest ip is 0x%x, updating map...\n", dest_ip);
    err = bpf_map_update_elem(arp_map_fd, &dest_ip, &mp.macaddr, BPF_ANY);
    if (err != 0) fprintf(stderr, "Fail create arp\n");
    // else printf("Success: create arp map for 0x%x\n", dest_ip);

    // printf("Success: create arp map\n");
}

void init_redirect_map_ulcl(struct bpf_object *bpf_obj) {
    int redirect_map_fd = find_map_fd(bpf_obj, "m_redirect_map");
    if (redirect_map_fd < 0) {
        printf("FAILURE: create fake redirect map\n");
        return;
    }

    
    __u32 n3_if = if_nametoindex("veth1");
    __u32 n9_if1 = if_nametoindex("veth9");
    __u32 n9_if2 = if_nametoindex("veth5");
    __u32 n6_if = if_nametoindex("veth11");

    __u32 dest_ip = htonl(SAT5GC_RAN_IP); // UE downlink
    __u32 direction = 0;    // key DOWNLINK = 0
    int err = bpf_map_update_elem(redirect_map_fd, &dest_ip, &n3_if, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to add m_redirect_interfaces for veth1,ip: %x\n", &dest_ip);
    else printf("Success: dest_ip : 0x%x, redirect tx is veth1, tx_index is 0x%x\n", dest_ip, n3_if);

    dest_ip = htonl(VETH10_IP); // DN1 uplink
    direction = 1;  // key UPLINK = 1
    err = bpf_map_update_elem(redirect_map_fd, &dest_ip, &n9_if1, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to add m_redirect_interfaces  for veth9:,ip:%x\n", &dest_ip);
    else printf("Success: dest_ip : 0x%x, redirect tx is veth9, tx_index is 0x%x\n", dest_ip, n9_if1);
    
    dest_ip = htonl(VETH6_IP); // DN2 uplink
    direction = 1;  // key UPLINK = 1
    err = bpf_map_update_elem(redirect_map_fd, &dest_ip, &n9_if2, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to add m_redirect_interfaces  for veth5,ip: %x\n", &dest_ip);
    else printf("Success: dest_ip : 0x%x, redirect tx is veth5, tx_index is 0x%x\n", dest_ip, n9_if2);

    dest_ip = htonl(VETH12_IP); // DN3 uplink
    direction = 1;  // key UPLINK = 1
    err = bpf_map_update_elem(redirect_map_fd, &dest_ip, &n6_if, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to add m_redirect_interfaces  for veth11,ip: %x\n", &dest_ip);
    else printf("Success: dest_ip : 0x%x, redirect tx is veth11, tx_index is 0x%x\n", dest_ip, n6_if);
}

void init_test_ulcl(struct bpf_object *bpf_obj) { 
    mac_wrapper mp;

    // printf("initing redirect map...\n");
    init_redirect_map_ulcl(bpf_obj); // 根据目的IP地址初始化重定向映射
    // printf("creating test arp...\n");
    create_test_arp_ulcl(bpf_obj); // 初始化arp映射
    // printf("creating test arp END ...\n");

    // dl_far1(bpf_obj);
    // dl_pdr1(bpf_obj);

    // ul_far(bpf_obj);
    // ul_pdr(bpf_obj);

    // dl_ulcl_pdr(bpf_obj);
    // dl_ulcl_far(bpf_obj);

    // dl_ulcl_pdr2(bpf_obj);
    // dl_ulcl_far2(bpf_obj);

    // ulcl_psa1_pdr(bpf_obj);
    // ulcl_psa1_far(bpf_obj);

    // ulcl_psa2_pdr(bpf_obj);
    // ulcl_psa2_far(bpf_obj);
}


