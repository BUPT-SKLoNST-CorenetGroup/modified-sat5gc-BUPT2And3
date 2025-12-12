#ifndef __UPF_CHECK_RULES_H__
#define __UPF_CHECK_RULES_H__

#include<stdio.h>
#include<stdlib.h>
#include<string.h>
#define CHECK_RULES_INTERVAL 1

#include "./utils/cJSON.h"

char *readFile(char *filename);

int stoi_IPV4(char *ip);

/**
 * @brief update pdr and far rules
 * 
 * @param bpf_obj a bpf_object to access corresponding rule bpf maps
 */
void check_rules(struct bpf_object *bpf_obj, int sem_id, void *addr);

#endif /* __UPF_CHECK_RULES_H__ */
