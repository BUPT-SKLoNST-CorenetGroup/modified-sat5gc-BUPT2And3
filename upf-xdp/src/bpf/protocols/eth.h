#if !defined(PROTOCOLS_ETH_H)
#define PROTOCOLS_ETH_H

#include <linux/if_ether.h>
#include "../utils/types.h"
#include <linux/bpf.h>

static u32 eth_handle(struct xdp_md *ctx, struct ethhdr *ethh, int context);


#endif // PROTOCOLS_ETH_H
