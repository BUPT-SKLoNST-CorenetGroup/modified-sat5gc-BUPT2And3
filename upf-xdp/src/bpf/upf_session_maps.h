#ifndef __UPF_SESSION_MAPS_H__
#define __UPF_SESSION_MAPS_H__

#include <linux/bpf.h>
#include <bpf/bpf_helpers.h>

#include "utils/types.h"
#include "pfcp/pfcp_pdr.h"
#include "pfcp/pfcp_far.h"

#define MAX_LENGTH 100
#define SESSION_PDRS_MAX_SIZE 200
#define SESSION_FARS_MAX_SIZE 200

#include "pfcp/pfcp_far.h"
#include "utils/types.h"

struct ip_pair {
	__u32 ue_ip;
	__u32 dn_ip;
};

struct bpf_map_def SEC("maps") my_fars = {
	.type        = BPF_MAP_TYPE_HASH,
	.key_size    = sizeof(u32), // teid
	.value_size  = sizeof(pfcp_far_t_),
	.max_entries = 20,
};

struct bpf_map_def SEC("maps") m_redirect_interfaces = {
	.type        = BPF_MAP_TYPE_DEVMAP,
	.key_size    = sizeof(u32), // direction
	.value_size  = sizeof(u32), // tx interface port
	.max_entries = 20,
};

struct bpf_map_def SEC("maps") m_redirect_map = {
	.type        = BPF_MAP_TYPE_HASH,
	.key_size    = sizeof(u32), // destination
	.value_size  = sizeof(u32), // tx interface port
	.max_entries = 20,
};

struct bpf_map_def SEC("maps") m_teid_pdr = {
	.type        = BPF_MAP_TYPE_HASH,
	.key_size    = sizeof(teid_t_),
	.value_size  = sizeof(pfcp_pdr_t_),
	.max_entries = 20,
};

struct bpf_map_def SEC("maps") m_ueip_pdr = {
	.type        = BPF_MAP_TYPE_HASH,
	.key_size    = sizeof(struct ip_pair), // ue ip
	// .key_size    = sizeof(u32), // ue ip
	.value_size  = sizeof(pfcp_pdr_t_),
	.max_entries = 20,
};

struct bpf_map_def SEC("maps") m_dnip_pdr = {
	.type        = BPF_MAP_TYPE_HASH,
	.key_size    = sizeof(u32), // ue ip
	.value_size  = sizeof(pfcp_pdr_t_),
	.max_entries = 20,
};

struct bpf_map_def SEC("maps") psa1_ueip_pdr = {
	.type        = BPF_MAP_TYPE_HASH,
	.key_size    = sizeof(u32), // ue ip
	.value_size  = sizeof(pfcp_pdr_t_),
	.max_entries = 20,
};

struct bpf_map_def SEC("maps") m_arp_table = {
	.type        = BPF_MAP_TYPE_HASH,
	.key_size    = sizeof(u32), // ipv4 address
	.value_size  = 6, // MAC address
	.max_entries = 16,
};


#endif /* __UPF_SESSION_MAPS_H__ */