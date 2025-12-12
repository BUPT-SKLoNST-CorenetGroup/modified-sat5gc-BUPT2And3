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


int find_map_fd(struct bpf_object *bpf_obj, const char *mapname);

static const unsigned char n3localip[4]={10,200,200,101};
static const unsigned char n6localip[4]={20,20,20,1};
static const unsigned char n3remoteip[4]={10,200,200,10};
static const unsigned char n6remoteip[4]={20,20,20,2};

/*创建一个 PDR，并将其添加到 BPF 映射中*/
void dl_pdr(struct bpf_object *bpf_obj) {
    // load pdr
    int pdr_map_fd = find_map_fd(bpf_obj, "m_ueip_pdr");
    if (pdr_map_fd < 0) {
        printf("FAILURE: create fake pdr\n");
        return;
    }

    // downlink
    // htonl 函数将 SAT5GC_UE_IP 的值从主机字节序转换为网络字节序
    __u32 dest_ip = htonl(SAT5GC_UE_IP);  // key 60.60.0.10 
    pfcp_pdr_t_ pdr;
    pdr.far_id.far_id = 2;
    pdr.outer_header_removal.outer_header_removal_description = OUTER_HEADER_REMOVAL_UDP_IPV4;
    pdr.pdi.source_interface.interface_value = INTERFACE_VALUE_CORE;
    pdr.pdi.ue_ip_address.ipv4_address = dest_ip;

    int err = bpf_map_update_elem(pdr_map_fd, &dest_ip, &pdr, BPF_ANY);
    if (err != 0) fprintf(stderr, "Fail create pdr\n");

}

/*设置下行链路的FAR*/
void dl_far(struct bpf_object *bpf_obj) {
    // load far struct
    int far_map_fd = find_map_fd(bpf_obj, "m_fars");
    if (far_map_fd < 0) {
        printf("FAILURE: create fake pdr\n");
        return;
    }

    //  downlink
    __u32 far_id = 2;   // key
    pfcp_far_t_ far;    // value
    far.apply_action.forw = 1; // 启用转发动作
    far.forwarding_parameters.destination_interface.interface_value = INTERFACE_VALUE_ACCESS; // 目标接口是接入网络
    far.forwarding_parameters.outer_header_creation.outer_header_creation_description = OUTER_HEADER_CREATION_GTPU_UDP_IPV4;
    far.forwarding_parameters.outer_header_creation.ipv4_address.s_addr = htonl(SAT5GC_RAN_IP);    // key 10.200.200.10
    // far.forwarding_parameters.outer_header_creation.port_number = 2152; // no need
    far.forwarding_parameters.outer_header_creation.teid = 1;

    int err = bpf_map_update_elem(far_map_fd, &far_id, &far, BPF_ANY); // 将 far_id 和 far 插入到 far_map_fd 指向的 BPF map 
    if (err != 0) fprintf(stderr, "Fail create far\n");

}

/* 在 ARP 表中创建测试条目 */
void create_test_arp(struct bpf_object *bpf_obj,int isn3, mac_wrapper mp) {
    int arp_map_fd = find_map_fd(bpf_obj, "m_arp_table");
    if (arp_map_fd < 0) {
        printf("fail to find arp_map_fd\n");
        return;
    }

    // modify these mac addr
    if (!isn3) {
    // donwlink to n3 remote veth0
        __u32 dest_ip = htonl(SAT5GC_RAN_IP);    // key 10.200.200.10
        //unsigned char d_dest[6] = {0x0e, 0x21, 0x83, 0xb2, 0x88, 0x29};    // 0e:21:83:b2:88:29
        int err = bpf_map_update_elem(arp_map_fd, &dest_ip, &mp.macaddr, BPF_ANY);
        if (err != 0) fprintf(stderr, "Fail create arp\n");
    } else {

    // uplink to n6 remote veth4
        __u32 dest_ip = htonl(VETH4_IP);
        //unsigned char d_dest4[6] = {0xda, 0xff, 0xf7, 0x1a, 0xd2, 0x8f}; // da:ff:f7:1a:d2:8f
        int err = bpf_map_update_elem(arp_map_fd, &dest_ip, &mp.macaddr, BPF_ANY);
        if (err != 0) fprintf(stderr, "Fail create arp\n");
    }

}

void init_redirect_map(struct bpf_object *bpf_obj, __u32 n3_if, __u32 n6_if) {
    int redirect_map_fd = find_map_fd(bpf_obj, "m_redirect_interfaces");
    if (redirect_map_fd < 0) {
        printf("fail to find redirect_map_fd\n");
        return;
    }

    __u32 direction = 0;    // key DOWNLINK = 0
    int err = bpf_map_update_elem(redirect_map_fd, &direction, &n3_if, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to add m_redirect_interfaces downlink\n");
    direction = 1;  // key UPLINK = 1
    err = bpf_map_update_elem(redirect_map_fd, &direction, &n6_if, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to add m_redirect_interfaces uplink\n");
}

#define SAT5GC_TEID 1

static void ul_pdr(struct bpf_object *bpf_obj) {
    // load pdr
    int pdr_map_fd = find_map_fd(bpf_obj, "m_teid_pdr");
    if (pdr_map_fd < 0) {
        fprintf(stderr, "failure: ul pdr\n");
        return;
    }

    // uplink
    teid_t_ teid = SAT5GC_TEID;
    pfcp_pdr_t_ pdr;
    pdr.far_id.far_id = 1;
    pdr.outer_header_removal.outer_header_removal_description = OUTER_HEADER_REMOVAL_GTPU_UDP_IPV4;
    pdr.pdi.source_interface.interface_value = INTERFACE_VALUE_ACCESS;
    pdr.pdi.fteid.teid = teid;

    int err = bpf_map_update_elem(pdr_map_fd, &teid, &pdr, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to insert pdr\n");
} 

/*设置上行链路的FAR*/
static void ul_far(struct bpf_object *bpf_obj) {
    int far_map_fd = find_map_fd(bpf_obj, "m_fars");
    if (far_map_fd < 0) {
        printf("failure: create fake pdr\n");
        return;
    }
    
    // uplink
    __u32 far_id = 1;
    pfcp_far_t_ far;
    far.apply_action.forw = 1; // 启用转发动作
    far.forwarding_parameters.destination_interface.interface_value = INTERFACE_VALUE_CORE; //目标接口是核心网络
    far.forwarding_parameters.outer_header_creation.outer_header_creation_description = OUTER_HEADER_CREATION_UDP_IPV4;
    
    int err = bpf_map_update_elem(far_map_fd, &far_id, &far, BPF_ANY);
    if (err != 0) fprintf(stderr, "fail to create far\n");
}

void init_test(struct bpf_object *bpf_obj, __u32 n3_if, __u32 n6_if, char *ifname, int isn3) {
    // dl_pdr(bpf_obj);
    // dl_far(bpf_obj);
    mac_wrapper mp;
    if (!isn3) {
        mp=getMac(ifname,n3localip,n3remoteip);
    } else {
        mp=getMac(ifname,n6localip,n6remoteip);
    }
    create_test_arp(bpf_obj,isn3,mp);
    init_redirect_map(bpf_obj, n3_if, n6_if);
    // ul_pdr(bpf_obj);
    // ul_far(bpf_obj);
}


