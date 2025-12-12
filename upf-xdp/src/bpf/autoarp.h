#ifndef AUTO_ARP_H
#define AUTO_ARP_H
#include <linux/if_ether.h> 

typedef struct {
    unsigned char macaddr[ETH_ALEN];
}mac_wrapper;

mac_wrapper getMac(const char * dev_name, const unsigned char *sender_ip,const unsigned char *target_ip);

#endif