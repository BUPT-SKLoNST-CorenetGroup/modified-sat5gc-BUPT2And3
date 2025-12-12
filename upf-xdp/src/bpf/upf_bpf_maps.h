#ifndef __UPF_BPF_MAPS_H__
#define __UPF_BPF_MAPS_H__

#include <linux/bpf.h>
#include <bpf/bpf_helpers.h>

#include <linux/types.h>

#include "ie/teid.h"

struct next_rule_prog_index_key {
  teid_t_ teid;
  u8 source_value;
  u32 ipv4_address;
};

struct bpf_map_def SEC("maps") m_next_rule_prog_index = {
    .type = BPF_MAP_TYPE_HASH,
    .key_size = sizeof(struct next_rule_prog_index_key),
    .value_size = sizeof(u32),
    .max_entries = 10,
};


struct bpf_map_def SEC("maps") m_next_rule_prog = {
    .type = BPF_MAP_TYPE_PROG_ARRAY,
    .key_size = sizeof(__u32),
    .value_size = sizeof(__s32),
    .max_entries = 16,
};


#endif /* __UPF_BPF_MAPS_H__ */