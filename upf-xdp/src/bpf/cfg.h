#include <linux/types.h>

// 10.200.200.101
#define LOCAL_IP 180930661
#define SAT5GC_UE_IP    0x3c3c000b  // ue ip 60.60.0.10
#define SAT5GC_RAN_IP   0x0ac8c80a  // n3 remote ip 10.200.200.10 veth0
#define SAT5GC_DN_IP    0x3c3c010a  // n6 remote ip 60.60.1.10
#define VETH3_IP        0x14141401
#define VETH4_IP        0x14141402  // n6 remote ip 20.20.20.2 veth4
#define VETH5_IP        0x0a6e6e65
#define VETH6_IP        0x0a6e6e66
#define VETH7_IP        0x1414000a
#define VETH8_IP        0x1414000b  // n6 remote ip veth8
#define VETH9_IP        0x0a646465  
#define VETH10_IP       0x0a646466
#define VETH11_IP       0x14140a01  // n6 local ip3 veth11
#define VETH12_IP       0x14140a02  // n6 remote ip3 veth12
#define ULCL_IP         0x0ac8c865  // ULCL ip 10.200.200.101 180930661
#define PSA1_IP         0x0a646466  // PSA1 ip 10.100.100.102 174351462
#define PSA2_IP         0x0a646468  // PSA2 ip 10.100.100.104 174351464

// typedef struct{
//     char ue_ip[16];
//     char ran_ip[16];
//     char dn_ip[16];
//     char veth4_ip[16];
//     char n3_local_ip[16];
//     char n6_local_ip[16];
//     char n3_remote_ip[16];
//     char n6_remote_ip[16];
// }NetworkConfig;

// typedef struct 
// {
//     uint32_t ue_ip_network;
//     uint32_t ran_ip_network;
//     uint32_t dn_ip_network;
//     uint32_t veth4_ip_network;
//     uint32_t n3_local_ip_network;
//     uint32_t n6_local_ip_network;
//     uint32_t n3_remote_ip_network;
//     uint32_t n6_remote_ip_network;
// }UPFConfig;

// extern NetworkConfig config;
// extern UPFConfig upfcfg;


// __u32 ue_ip = 0x3c3c000a;
// __u32 ran_ip = 0x0ac8c80a;
// __u32 dn_ip = 0x3c3c010a;
// __u32 veth4_ip = 0x14141402;
// // __u32 n3localip = 0x65c80a0a;
// // __u32 n6localip = 0x01141414;
// // __u32 n3remoteip = 0x0a0ac80a;
// // __u32 n6remoteip = 0x02141414;
