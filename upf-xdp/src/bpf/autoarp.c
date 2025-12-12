#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <errno.h>

#include <sys/socket.h>
#include <sys/ioctl.h>
#include <arpa/inet.h>

#include <linux/if.h>
#include <linux/if_packet.h>
#include <linux/if_ether.h>
#include <linux/if_arp.h>

#include "autoarp.h"

#define IPV4_LENGTH 4
#define Dev "veth1"   // 网卡名
#define buffer_len 60 // ARP请求包大小为60B,抓包时会抓到一些42B的包，这是抓包软件没有显示18B的Padding字段，Padding全0填充在包的末尾
#define MAX_RETRIES 5

#define SUCCESS 0
#define FAILURE 1
/*ARP包结构*/
/*字段顺序不可更改，发包时是直接将buffer发出*/
struct arp_head
{
    unsigned short hardware_type;         // 硬件类型#1:Ethernet
    unsigned short protocol_type;         // 协议类型#0x0800:IPv4
    unsigned char hardware_size;          // MAC地址长度#6
    unsigned char protocol_size;          // IP地址长度#4
    unsigned short opcode;                // ARP类型#1:request;2:reply
    unsigned char sender_mac[ETH_ALEN];   // 源MAC地址
    unsigned char sender_ip[IPV4_LENGTH]; // 源IP地址
    unsigned char target_mac[ETH_ALEN];   // 目标MAC地址
    unsigned char target_ip[IPV4_LENGTH]; // 目标IP地址
};

/*发送ARP请求*/
int send_arp(int sock_fd, const char *dev_name, const unsigned char *sender_ip, const unsigned char *target_ip)
{
    unsigned char buffer[buffer_len];
    memset(buffer, 0, buffer_len);
    // 创建以太网头部指针,指向buffer
    struct ethhdr *eth_req = (struct ethhdr *)buffer;
    // 创建ARP包指针，指向buffer的后46字节，因为以太网头包含：2*6B(MAC地址)+2B(协议地址)=14B
    struct arp_head *arp_req = (struct arp_head *)(buffer + 14);
    // 创建sockaddr_ll结构地址
    struct sockaddr_ll sock_addr;
    /**获取网卡等需要的信息
     * ifreq结构体可以用于设置或者获取网卡等相关信息,定义在if.h中
     * 配合ioctl()一起使用
     * ioctl()的具体参数用法和系统实现相关，不是通用的，具体参见ioctls.h
     * 以下获取的信息都会保存在ifreq不同字段之中
     */
    struct ifreq ifr;

    // printf("Setting up device name...\n");
    /*根据网卡设备名获取Index*/
    strcpy(ifr.ifr_name, dev_name);
    if (ioctl(sock_fd, SIOCGIFINDEX, &ifr) == -1)
    {
        perror("SIOCGIFINDEX");
        exit(-1);
    }
    int ifindex = ifr.ifr_ifindex;

    // printf("Getting MAC address...\n");
    /*获取网卡设备MAC地址*/
    if (ioctl(sock_fd, SIOCGIFHWADDR, &ifr) == -1)
    {
        perror("SIOCGIFHWADDR");
        exit(-1);
    }
    // printf("Filling MAC addresses...\n");
    /*将MAC地址写入所需结构*/
    for (int i = 0; i < 6; i++)
    {
        // 以太网帧的目标MAC，即广播MAC，全1
        eth_req->h_dest[i] = (unsigned char)0xff;
        // ARP请求包目标MAC，全0
        arp_req->target_mac[i] = (unsigned char)0x00;
        // 以太网帧源MAC，即本机MAC
        // ifr_hwaddr是sockaddr结构体格式
        eth_req->h_source[i] = (unsigned char)ifr.ifr_hwaddr.sa_data[i];
        // ARP请求包源MAC，即本机MAC
        arp_req->sender_mac[i] = (unsigned char)ifr.ifr_hwaddr.sa_data[i];
        // sockaddr中的MAC，也是本地MAC
        sock_addr.sll_addr[i] = (unsigned char)ifr.ifr_hwaddr.sa_data[i];
    }

    /*完善sockaddr_ll结构体*/
    sock_addr.sll_family = PF_PACKET;
    sock_addr.sll_protocol = htons(ETH_P_ARP);
    sock_addr.sll_ifindex = ifindex;
    sock_addr.sll_hatype = htons(ARPHRD_ETHER);
    sock_addr.sll_halen = ETH_ALEN;

    /*完善以太网帧头*/
    eth_req->h_proto = htons(ETH_P_ARP);
    // printf("Filling ARP packet...\n");
    /*完善ARP包头*/
    arp_req->hardware_type = htons(0x01);
    arp_req->protocol_type = htons(ETH_P_IP);
    arp_req->hardware_size = ETH_ALEN;
    arp_req->protocol_size = IPV4_LENGTH;
    arp_req->opcode = htons(ARPOP_REQUEST);
    memcpy(arp_req->sender_ip, sender_ip, IPV4_LENGTH);
    memcpy(arp_req->target_ip, target_ip, IPV4_LENGTH);
    // printf("Sending ARP request...\n");
    /*发送ARP请求*/
    if (sendto(sock_fd, buffer, 60, 0, (struct sockaddr *)&sock_addr, sizeof(sock_addr)) == -1)
    {
        perror("sendto()");
        exit(-1);
    }
    // printf("Send ARP request...\n");
    return SUCCESS;
}

int recv_arp(int sockfd, const unsigned char *target_ip, unsigned char *target_mac) {
    int rtval;
    unsigned char buffer[buffer_len];
    struct timeval timeout;
    timeout.tv_sec = 5; // 5 seconds timeout
    timeout.tv_usec = 0;

    memset(buffer, 0, sizeof(buffer));
    setsockopt(sockfd, SOL_SOCKET, SO_RCVTIMEO, (const char*)&timeout, sizeof(timeout));

    for (int i = 0; i < MAX_RETRIES; i++) {
        rtval = recvfrom(sockfd, buffer, sizeof(buffer), 0, NULL, NULL);
        if (rtval > 0) {
            struct arp_head *arp_res = (struct arp_head *)(buffer + 14);
            if (htons(ARPOP_REPLY) == arp_res->opcode) {
                if (memcmp(arp_res->sender_ip, target_ip, 4) == 0) {
                    for (int i = 0; i < ETH_ALEN; i++)
                        printf("%02X ", arp_res->sender_mac[i]);
                    printf("\n");
                    memcpy(target_mac, arp_res->sender_mac, ETH_ALEN);
                    return SUCCESS;
                }
            }
        } else if (rtval < 0) {
            if (errno == EWOULDBLOCK || errno == EAGAIN) {
                printf("recvfrom() timed out, retrying...\n");
                continue;
            }
            perror("recvfrom()");
            return FAILURE;
        }
        usleep(100000); // Sleep for 100ms before retrying
    }
    return FAILURE;
}

mac_wrapper getMac(const char *dev_name, const unsigned char *sender_ip, const unsigned char *target_ip)
{
    int sock_fd = socket(AF_PACKET, SOCK_RAW, htons(ETH_P_ARP));
    if (sock_fd == -1) {
        perror("socket()");
        exit(-1);
    }

    mac_wrapper ret;
    // printf("Sending ARP request on interface %s...\n", dev_name);
    fflush(stdout);
    if (send_arp(sock_fd, dev_name, sender_ip, target_ip) == FAILURE) {
        close(sock_fd);
        fprintf(stderr, "Failed to send ARP request\n");
        exit(-1);
    }

    // printf("Receiving ARP reply...\n");
    fflush(stdout);
    if (recv_arp(sock_fd, target_ip, ret.macaddr) == FAILURE) {
        close(sock_fd);
        fprintf(stderr, "Failed to receive ARP reply\n");
        exit(-1);
    }

    // printf("Closing socket...\n");
    close(sock_fd);
    // printf("Socket closed, returning MAC address...\n");
    return ret;
}
