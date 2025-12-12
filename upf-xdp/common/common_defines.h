#ifndef __COMMON_DEFINES_H
#define __COMMON_DEFINES_H

#include <net/if.h>
#include <linux/types.h>
#include <stdbool.h>

struct config {
	__u32 xdp_flags;	// XDP标志
	int ifindex; // 网络接口的索引
	char *ifname; // 网络接口的名称
	char ifname_buf[IF_NAMESIZE]; // 网络接口的名称缓冲区
	int redirect_ifindex; // 重定向网络接口的索引
	char *redirect_ifname; // 重定向网络接口的名称
	char redirect_ifname_buf[IF_NAMESIZE]; // 重定向网络接口的名称缓冲区
	bool do_unload;// 是否卸载XDP程序
	bool reuse_maps;// 是否重用maps
	char pin_dir[512]; // maps的pin目录
	char filename[512]; // XDP程序的文件名
	char progsec[32]; // XDP程序的段名
	char upftype[16]; // UPF类型
	char src_mac[18]; // 源MAC地址
	char dest_mac[18]; // 目的MAC地址
	char target[5]; // 目标
	__u16 xsk_bind_flags; // XSK绑定标志 AF_XDP socket
	int xsk_if_queue; // XSK接口队列
	bool xsk_poll_mode; // XSK轮询模式
};

/* Defined in common_params.o */
extern int verbose;

/* Exit return codes */
#define EXIT_OK 		 0 /* == EXIT_SUCCESS (stdlib.h) man exit(3) */
#define EXIT_FAIL		 1 /* == EXIT_FAILURE (stdlib.h) man exit(3) */
#define EXIT_FAIL_OPTION	 2
#define EXIT_FAIL_XDP		30
#define EXIT_FAIL_BPF		40

#endif /* __COMMON_DEFINES_H */
