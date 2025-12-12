#ifndef __BPF_PROGRAMS_H__
#define __BPF_PROGRAMS_H__

// 用于tail call的ebpf program的index和名字
typedef enum{
    xdp_entry_point_e,
    xdp_uplink_entry_point_e,
    xdp_downlink_entry_point_e,
    upf_next_program_n_next,
} upf_next_program_t;

const char *next_program_names[upf_next_program_n_next] = {
    [xdp_entry_point_e] = "xpd_entry_point",
    [xdp_uplink_entry_point_e] = "xdp_uplink_entry_point",
    [xdp_downlink_entry_point_e] = "xdp_downlink_entry_point",
};

#endif /* __BPF_PROGRAMS_H__ */