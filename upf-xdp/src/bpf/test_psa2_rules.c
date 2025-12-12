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

#ifdef VETH8_IP
// n6 remote ip veth8 20.20.0.11
#define VETH8_IP 0x1414000b
#endif

#ifdef ULCL_IP
// ULCL ip
#define ULCL_IP 0x0ac8c865
#endif

#ifdef PSA1_IP
// PSA1 ip 10.100.100.102 174351462
#define PSA1_IP 0x0a646466
#endif

#ifdef PSA2_IP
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

// 上行流量 转发给DN
void psa2_dn_pdr(struct bpf_object * bpf_obj) {
    int pdr_map_fd = find_map_fd(bpf_obj, "m_teid_pdr");
    if (pdr_map_fd < 0) {
        fprintf(stderr, "failure: ul pdr\n");
        return;
    }

    teid_t_ teid = 202;
    pfcp_pdr_t_ pdr;
    pdr.far_id.far_id = 7;
    pdr.outer_header_removal.outer_header_removal_description = OUTER_HEADER_REMOVAL_GTPU_UDP_IPV4;
    pdr.pdi.source_interface.interface_value = INTERFACE_VALUE_CORE;
    pdr.pdi.fteid.teid = teid;

    int err = bpf_map_update_elem(pdr_map_fd, &teid, &pdr, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to insert pdr\n");
}

void psa2_dn_far(struct bpf_object *bpf_obj) {
    int far_map_fd = find_map_fd(bpf_obj, "m_fars");
    if (far_map_fd < 0) {
        printf("failure: create fake pdr\n");
        return;
    }

    __u32 far_id = 7;
    pfcp_far_t_ far;
    far.apply_action.forw = 1;
    far.forwarding_parameters.destination_interface.interface_value = INTERFACE_VALUE_CORE;
    far.forwarding_parameters.outer_header_creation.outer_header_creation_description = OUTER_HEADER_CREATION_UDP_IPV4;
    far.forwarding_parameters.outer_header_creation.ipv4_address.s_addr = htonl(VETH8_IP); // DN IP
    far.forwarding_parameters.outer_header_creation.teid = 301; // 没用到

    int err = bpf_map_update_elem(far_map_fd, &far_id, &far, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to create far\n");
}

// 下行流量
void psa2_ran_pdr(struct bpf_object *bpf_obj) {
    int pdr_map_fd = find_map_fd(bpf_obj, "m_ueip_pdr");
    if (pdr_map_fd < 0) {
        fprintf(stderr, "failure: dl pdr\n");
        return;
    }

    __u32 dest_ip = htonl(VETH8_IP);
    pfcp_pdr_t_ pdr;
    pdr.far_id.far_id = 8;
    pdr.outer_header_removal.outer_header_removal_description = OUTER_HEADER_REMOVAL_UDP_IPV4;
    pdr.pdi.source_interface.interface_value = INTERFACE_VALUE_CORE;
    pdr.pdi.ue_ip_address.ipv4_address = dest_ip;

    int err = bpf_map_update_elem(pdr_map_fd, &dest_ip, &pdr, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to insert pdr\n");
}

void psa2_ran_far(struct bpf_object *bpf_obj) {
    int far_map_fd = find_map_fd(bpf_obj, "m_fars");
    if (far_map_fd < 0) {
        printf("failure: create fake pdr\n");
        return;
    }

    __u32 far_id = 8;
    pfcp_far_t_ far;
    far.apply_action.forw = 1;
    far.forwarding_parameters.destination_interface.interface_value = INTERFACE_VALUE_CORE;
    far.forwarding_parameters.outer_header_creation.outer_header_creation_description = OUTER_HEADER_CREATION_GTPU_UDP_IPV4;
    far.forwarding_parameters.outer_header_creation.ipv4_address.s_addr = htonl(VETH5_IP);
    far.forwarding_parameters.outer_header_creation.teid = 203;

    int err = bpf_map_update_elem(far_map_fd, &far_id, &far, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to create far\n");
}

/* 在 ARP 表中创建测试条目 */
void create_test_arp_psa2(struct bpf_object *bpf_obj) {
    printf("finding arp map...\n");
    mac_wrapper mp;
    int arp_map_fd = find_map_fd(bpf_obj, "m_arp_table");
    if (arp_map_fd < 0) {
        printf("fail to find arp_map_fd\n");
        return;
    }

    printf("geting mac...\n");
    // uplink
    mp = getMac("veth7",n6localip_2,n6remoteip_2);
    __u32 dest_ip = htonl(VETH8_IP); // n6 remote ip 1
    printf("dest ip is 0x%x, updating map...\n", dest_ip);
    int err = bpf_map_update_elem(arp_map_fd, &dest_ip, &mp.macaddr, BPF_ANY);
    if (err != 0) fprintf(stderr, "Fail create arp\n");
    else printf("Success: create arp map for 0x%x\n", dest_ip);

    // downlink
    mp = getMac("veth6",n9remoteip_2,n9localip_2);
    dest_ip = htonl(VETH5_IP); // n6 remote ip 2
    printf("dest ip is 0x%x, updating map...\n", dest_ip);
    err = bpf_map_update_elem(arp_map_fd, &dest_ip, &mp.macaddr, BPF_ANY);
    if (err != 0) fprintf(stderr, "Fail create arp\n");
    else printf("Success: create arp map for 0x%x\n", dest_ip);

    printf("Success: create arp map\n");
}

void init_redirect_map_psa2(struct bpf_object *bpf_obj) {
    int redirect_map_fd = find_map_fd(bpf_obj, "m_redirect_map"); // 这里为了与ulcl保存的map区分，修改了map名字
    if (redirect_map_fd < 0) {
        printf("FAILURE: create fake redirect map\n");
        return;
    }

    // 这里还要考虑一下怎么设置 同样目的IP的
    // __u32 dest_ip = htonl(ULCL_IP); // UE downlink
    __u32 n6_if = if_nametoindex("veth7");
    __u32 n9_if = if_nametoindex("veth6");
    __u32 direction = 0;    // key DOWNLINK = 0
    // int err = bpf_map_update_elem(redirect_map_fd, &dest_ip, &n9_if, BPF_ANY);
    // if (err != 0) fprintf(stderr, "fail to add m_redirect_interfaces downlink\n");

    __u32 dest_ip = htonl(VETH8_IP); // DN2 uplink
    // direction = 1;  // key UPLINK = 1
    int err = bpf_map_update_elem(redirect_map_fd, &dest_ip, &n6_if, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to add m_redirect_interfaces uplink\n");
    else printf("Success: VETH8 dest_ip : 0x%x, redirect tx is veth7, tx_index is 0x%x\n", dest_ip, n6_if);

    dest_ip = htonl(VETH5_IP); // DN2 uplink
    // direction = 1;  // key UPLINK = 1
    err = bpf_map_update_elem(redirect_map_fd, &dest_ip, &n9_if, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to add m_redirect_interfaces %x\n", &dest_ip);
    else printf("Success: VETH5 dest_ip : 0x%x, redirect tx is veth6, tx_index is 0x%x\n", dest_ip, n9_if);
}

void init_test_psa2(struct bpf_object *bpf_obj) { 
    // create_test_arp(bpf_obj,mp); // ulcl已经创建了arp_map
    init_redirect_map_psa2(bpf_obj);
    
    printf("creating test arp...\n");
    create_test_arp_psa2(bpf_obj); // 初始化arp映射
    
    // psa2_dn_pdr(bpf_obj);
    // psa2_dn_far(bpf_obj);

    // psa2_ran_pdr(bpf_obj);
    // psa2_ran_far(bpf_obj);
}