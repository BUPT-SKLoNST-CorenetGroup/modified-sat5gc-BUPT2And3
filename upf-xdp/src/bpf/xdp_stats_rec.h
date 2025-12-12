
#ifndef __XDP_STATS_REC_H__
#define __XDP_STATS_REC_H__

#include <linux/bpf.h>
#include <bpf/bpf_helpers.h>

#include "utils/logger.h"


// 在不同的内核.o中include同一map，行为未知

/* Used by BPF-prog kernel side BPF-progs and userspace programs,
 * for sharing xdp_stats common struct and DEFINEs.
 */

/* This is the data record stored in the map */
struct datarec {
  __u64 rx_packets;
  __u64 rx_bytes;
};

#ifndef XDP_ACTION_MAX
#define XDP_ACTION_MAX (XDP_REDIRECT + 1)
#endif

static const char *xdp_action_names[XDP_ACTION_MAX] = {
  [XDP_ABORTED] = "XDP_ABORTED",
  [XDP_DROP] = "XDP_DROP",
  [XDP_PASS] = "XDP_PASS",
  [XDP_TX] = "XDP_TX",
  [XDP_REDIRECT] = "XDP_REDIRECT"
};

/* Used *ONLY* by BPF-prog running kernel side. */

/* Keeps stats per (enum) xdp_action */
struct bpf_map_def SEC("maps") mc_stats = {
    .type = BPF_MAP_TYPE_PERCPU_ARRAY,
    .key_size = sizeof(__u32),
    .value_size = sizeof(struct datarec),
    .max_entries = XDP_ACTION_MAX,
};

/**
 * @brief Record actions in map.
 *
 * @param ctx Ther user accessible metadata for XDP packet hook.
 * @param action The action to be recorded.
 * @return __u32 The XDP action.
 */
static __u32 xdp_stats_record_action(struct xdp_md *ctx, __u32 action)
{
  if(action >= XDP_ACTION_MAX) {
    bpf_debug("Error: Invalid action\n");
    return XDP_ABORTED;
  }

  /* Lookup in kernel BPF-side return pointer to actual data record */
  struct datarec *rec = bpf_map_lookup_elem(&mc_stats, &action);
  if(!rec) {
    bpf_debug("Error: Invalid datarec\n");
    return XDP_ABORTED;
  }

  /* BPF_MAP_TYPE_PERCPU_ARRAY returns a data record specific to current
   * CPU and XDP hooks runs under Softirq, which makes it safe to update
   * without atomic operations.
   */
  rec->rx_packets++;
  rec->rx_bytes += (ctx->data_end - ctx->data);

  return action;
}



#endif /* __XDP_STATS_REC_H__ */