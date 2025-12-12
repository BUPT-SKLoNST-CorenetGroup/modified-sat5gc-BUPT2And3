# SPDX-License-Identifier: (GPL-2.0 OR BSD-2-Clause)

# XDP 内核程序
XDP_TARGETS  := xdp_entry_kern
# 用户空间
USER_TARGETS := xdp_loader
# USER_T_C := xdp_loader.c test_rules.c upf_check_rules.c cJSON.c autoarp.c utils/sem.c
# USER_TARGETS := xdp_load_ulcl
USER_T_C := xdp_loader.c test_rules.c test_ulcl_rules.c test_psa1_rules.c test_psa2_rules.c upf_check_rules.c cJSON.c autoarp.c utils/sem.c

# 指定库和公共代码的位置
LIBBPF_DIR = ../../libbpf/src/
COMMON_DIR = ../../common/

# 返回系统的架构名称
ARCH = $(shell uname -p)

PJINCLUDE += -I./utils/ 
ifeq ($(ARCH), aarch64)
	PJINCLUDE += -I/usr/include/aarch64-linux-gnu/
endif
PJINCLUDE += -I./

include $(COMMON_DIR)/common.mk

