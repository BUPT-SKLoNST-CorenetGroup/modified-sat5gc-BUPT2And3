#ifndef __TEST_RULES_H__
#define __TEST_RULES_H__

void init_test(struct bpf_object *bpf_obj, __u32 n3_if, __u32 n6_if, char *ifname, int isn3);

void init_test_ulcl(struct bpf_object *bpf_obj);
void init_test_psa1(struct bpf_object *bpf_obj);
void init_test_psa2(struct bpf_object *bpf_obj);

#endif /* __TEST_RULES_H__ */