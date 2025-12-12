static const char *__doc__ = "XDP loader\n"
	" - Specify BPF-object --filename to load \n"
	" - and select BPF section --progsec name to XDP-attach to --dev\n";


#include <stdio.h>
#include <string.h>
#include <errno.h>
#include <stdlib.h>
#include <unistd.h>

#include <bpf/bpf.h>
#include <bpf/libbpf.h>


#include <linux/if_link.h> /* depend on kernel-headers installed */

#include "../../common/common_params.h"
#include "../../common/common_user_bpf_xdp.h"

#include "bpf_programs.h"
#include "test_rules.h"
#include "upf_check_rules.h"
#include "autoarp.h"
#include "utils/sem.h"

static const char *default_filename = "xdp_entry_kern.o";
static const char *default_progsec = "xdp_entry_point";

static const struct option_wrapper long_options[] = {
	{{"help",        no_argument,		NULL, 'h' },
	 "Show help", false},

	{{"dev",         required_argument,	NULL, 'd' },
	 "Operate on device <ifname>", "<ifname>", true}, 
	 
	{{"redirect dev", required_argument,NULL, 'r'},
	 "redirect to dev <ifname>","<ifname>",false}, // 原为true

	{{"skb-mode",    no_argument,		NULL, 'S' },
	 "Install XDP program in SKB (AKA generic) mode"},

	{{"native-mode", no_argument,		NULL, 'N' },
	 "Install XDP program in native mode"},

	{{"target", required_argument,		NULL, 't' },
	 "target network interface","",false}, // 原为true

	{{"auto-mode",   no_argument,		NULL, 'A' },
	 "Auto-detect SKB or native mode"},

	{{"offload-mode",no_argument,		NULL, 3 },
	 "Hardware offload XDP program to NIC"},

	{{"force",       no_argument,		NULL, 'F' },
	 "Force install, replacing existing program on interface"},

	{{"unload",      no_argument,		NULL, 'U' },
	 "Unload XDP program instead of loading"},

	{{"quiet",       no_argument,		NULL, 'q' },
	 "Quiet mode (no output)"},

	{{"filename",    required_argument,	NULL,  1  },
	 "Load program from <file>", "<file>"},

	{{"progsec",    required_argument,	NULL,  2  },
	 "Load program in <section> of the ELF file", "<section>"}, // 用于指定要加载的 BPF 程序的名称

    {{"upftype", required_argument,         NULL, 'y' },
    "ULCL or PSA1 or PSA2", "<upf>", true},

	{{0, 0, NULL,  0 }, NULL, false}
};

/*列出 BPF 对象中所有可用的 XDP 程序的名称。*/
static void list_avail_progs(struct bpf_object *obj)
{
	struct bpf_program *pos;

	printf("BPF object (%s) listing avail --progsec names\n",
	       bpf_object__name(obj)); // xdp_entry_kern

	bpf_object__for_each_program(pos, obj) {
		if (bpf_program__is_xdp(pos))
			// xdp_entry_point
			printf(" %s\n", bpf_program__title(pos, false));
	}
}

/*加载 BPF 对象文件并返回 bpf_object 对象。*/
struct bpf_object *__load_bpf_object_file_simple(const char *filename)
{
	int first_prog_fd = -1; // 存储第一个加载的程序的文件描述符
	struct bpf_object *obj; // 用于存储加载的 BPF 对象
	int err;

	/* This struct allow us to set ifindex, this features is used
	 * for hardware offloading XDP programs.
	 */
	struct bpf_prog_load_attr prog_load_attr = {
		.prog_type	= BPF_PROG_TYPE_XDP, // 表示要加载的是一个 XDP 程序
	};
	prog_load_attr.file = filename;

	/* Use libbpf for extracting BPF byte-code from BPF-ELF object, and
	 * loading this into the kernel via bpf-syscall
	 */
	err = bpf_prog_load_xattr(&prog_load_attr, &obj, &first_prog_fd);
	if (err) {
		fprintf(stderr, "ERR: loading BPF-OBJ file(%s) (%d): %s\n",
			filename, err, strerror(-err));
		return NULL;
	}

	return obj;
}

/*用于在给定的 BPF 对象中查找指定名称的 BPF map，并返回该 map 的文件描述符*/
int find_map_fd(struct bpf_object *bpf_obj, const char *mapname)
{
	struct bpf_map *map;
	int map_fd = -1;

	map = bpf_object__find_map_by_name(bpf_obj, mapname);
        if (!map) {
		fprintf(stderr, "ERR: cannot find map by name: %s\n", mapname);
		goto out;
	}

	map_fd = bpf_map__fd(map);
 out:
	return map_fd;
}


// 用于tail call的map
static int __check_map_fd_info(int map_fd, struct bpf_map_info *info,
			       struct bpf_map_info *exp)
{
	__u32 info_len = sizeof(*info);
	int err;

	if (map_fd < 0)
		return EXIT_FAIL;

        /* BPF-info via bpf-syscall */
	err = bpf_obj_get_info_by_fd(map_fd, info, &info_len);
	if (err) {
		fprintf(stderr, "ERR: %s() can't get info - %s\n",
			__func__,  strerror(errno));
		return EXIT_FAIL_BPF;
	}

	if (exp->key_size && exp->key_size != info->key_size) {
		fprintf(stderr, "ERR: %s() "
			"Map key size(%d) mismatch expected size(%d)\n",
			__func__, info->key_size, exp->key_size);
		return EXIT_FAIL;
	}
	if (exp->value_size && exp->value_size != info->value_size) {
		fprintf(stderr, "ERR: %s() "
			"Map value size(%d) mismatch expected size(%d)\n",
			__func__, info->value_size, exp->value_size);
		return EXIT_FAIL;
	}
	if (exp->max_entries && exp->max_entries != info->max_entries) {
		fprintf(stderr, "ERR: %s() "
			"Map max_entries(%d) mismatch expected size(%d)\n",
			__func__, info->max_entries, exp->max_entries);
		return EXIT_FAIL;
	}
	if (exp->type && exp->type  != info->type) {
		fprintf(stderr, "ERR: %s() "
			"Map type(%d) mismatch expected type(%d)\n",
			__func__, info->type, exp->type);
		return EXIT_FAIL;
	}

	return 0;
}

/*从 BPF map 中获取指定键的值*/
void map_get_value_array(int fd, __u32 key, void *value)
{
	if ((bpf_map_lookup_elem(fd, &key, value)) != 0) {
		fprintf(stderr,
			"ERR: bpf_map_lookup_elem failed key:0x%X\n", key);
	}
}

/*将一个 BPF 程序添加到一个 BPF map 中*/
static void add_prog_map(struct bpf_object *bpf_obj, const char *segname, int index, int prog_map_fd) {
        /* Find a matching BPF prog section name */
	struct bpf_program *bpf_prog = bpf_object__find_program_by_title(bpf_obj, segname);
	if (!bpf_prog) {
		fprintf(stderr, "ERR: finding progsec: %s\n", segname);
		exit(EXIT_FAIL_BPF);
	}

	int prog_fd = bpf_program__fd(bpf_prog); // 获取 bpf_prog 的文件描述符
	if (prog_fd <= 0) {
		fprintf(stderr, "ERR: bpf_program__fd failed\n");
		exit(EXIT_FAIL_BPF);
	}
	printf("prog_fd: %d\n", prog_fd);

    __u32 key = index;

    if (bpf_map_update_elem(prog_map_fd, &key, &prog_fd, BPF_ANY) != 0) {
		fprintf(stderr,
			"ERR: bpf_map_lookup_elem failed key:0x%X\n", key);
	}

	int val0;
	map_get_value_array(prog_map_fd, key, &val0);
	printf("val0 %d\n", val0);
	printf("Succeed to add %d %s\n", index, segname);
}

/*加载BPF对象文件*/
struct bpf_object *__load_bpf_object_file(const char *filename, int ifindex)
{
	int first_prog_fd = -1;
	struct bpf_object *obj;
	int err;

	/* This struct allow us to set ifindex, this features is used
	 * for hardware offloading XDP programs.
	 */
	struct bpf_prog_load_attr prog_load_attr = {
		.prog_type	= BPF_PROG_TYPE_XDP,
		.ifindex	= ifindex,
	};
	prog_load_attr.file = filename;

	/* Use libbpf for extracting BPF byte-code from BPF-ELF object, and
	 * loading this into the kernel via bpf-syscall
	 */
	err = bpf_prog_load_xattr(&prog_load_attr, &obj, &first_prog_fd);
	if (err) {
		fprintf(stderr, "ERR: loading BPF-OBJ file(%s) (%d): %s\n",
			filename, err, strerror(-err));
		return NULL;
	}

	return obj;
}

struct bpf_object *__load_bpf_and_xdp_attach(struct config *cfg)
{
	struct bpf_program *bpf_prog;
	struct bpf_object *bpf_obj;
	int offload_ifindex = 0;
	int prog_fd = -1;
	int err;

	/* If flags indicate hardware offload, supply ifindex */
	if (cfg->xdp_flags & XDP_FLAGS_HW_MODE)
		offload_ifindex = cfg->ifindex;

	/* Load the BPF-ELF object file and get back libbpf bpf_object */
	bpf_obj = __load_bpf_object_file(cfg->filename, offload_ifindex);
	if (!bpf_obj) {
		fprintf(stderr, "ERR: loading file: %s\n", cfg->filename);
		exit(EXIT_FAIL_BPF);
	}
	/* At this point: All XDP/BPF programs from the cfg->filename have been
	 * loaded into the kernel, and evaluated by the verifier. Only one of
	 * these gets attached to XDP hook, the others will get freed once this
	 * process exit.
	 */

	/* Find a matching BPF prog section name */
	bpf_prog = bpf_object__find_program_by_title(bpf_obj, cfg->progsec);
	if (!bpf_prog) {
		fprintf(stderr, "ERR: finding progsec: %s\n", cfg->progsec);
		exit(EXIT_FAIL_BPF);
	}

	prog_fd = bpf_program__fd(bpf_prog);
	if (prog_fd <= 0) {
		fprintf(stderr, "ERR: bpf_program__fd failed\n");
		exit(EXIT_FAIL_BPF);
	}

	/* At this point: BPF-progs are (only) loaded by the kernel, and prog_fd
	 * is our select file-descriptor handle. Next step is attaching this FD
	 * to a kernel hook point, in this case XDP net_device link-level hook.
	 */
	err = xdp_link_attach(cfg->ifindex, cfg->xdp_flags, prog_fd);
	if (err)
		exit(err);

	return bpf_obj;
}

int main(int argc, char **argv) {

    // 加载xdp section
    struct bpf_object *bpf_obj;

    struct config cfg = {
		.xdp_flags = XDP_FLAGS_UPDATE_IF_NOEXIST | XDP_FLAGS_DRV_MODE,
		.ifindex   = -1,
		.do_unload = false,
	};
	/* Set default BPF-ELF object file and BPF program name */
	strncpy(cfg.filename, default_filename, sizeof(cfg.filename));
	strncpy(cfg.progsec,  default_progsec,  sizeof(cfg.progsec)); // 如果未指定progsec 默认是xdp entry point
	/* Cmdline options can change these */
	parse_cmdline_args(argc, argv, long_options, &cfg, __doc__);


    /* Required option */
	if (cfg.ifindex == -1) {
        // 指定了xdp程序要挂载到的接口
		fprintf(stderr, "ERR: required option --dev missing\n");
		usage(argv[0], __doc__, long_options, (argc == 1));
		return EXIT_FAIL_OPTION;
	}
	if (cfg.do_unload)
		return xdp_link_detach(cfg.ifindex, cfg.xdp_flags, 0);

    // 挂载xdp程序
    bpf_obj = __load_bpf_and_xdp_attach(&cfg);
	if (!bpf_obj)
		return EXIT_FAIL_BPF;

	if (verbose)
		list_avail_progs(bpf_obj);

   	if (verbose) {
		printf("Success: Loaded BPF-object(%s) and used section(%s)\n",
		       cfg.filename, cfg.progsec);
		printf(" - XDP prog attached on device:%s(ifindex:%d)\n",
		       cfg.ifname, cfg.ifindex);
	}

	// print avaliable maps
	struct bpf_map *pos;
	printf("\n%s avaliable maps:\n", "xdp_entry_kern.c");
	bpf_object__for_each_map(pos, bpf_obj) {
		printf(" %s\n", bpf_map__name(pos));
	}
	

    // 初始化map
	__u32 n3_ifindex = if_nametoindex("veth1");
	__u32 n6_ifindex = if_nametoindex("veth3");
    // init_test(bpf_obj, n3_ifindex, n6_ifindex,cfg.redirect_ifname,isn3);
    // 这部分逻辑修改为根据xdp程序要实现的upf来初始化map规则 需要添加一个参数
    if(strcmp(cfg.upftype,"ulcl")==0){
        init_test_ulcl(bpf_obj);
        printf("Succeed to init test rules for ulcl\n");
    } else if (strcmp(cfg.upftype,"psa1")==0){
        init_test_psa1(bpf_obj);
        printf("Succeed to init test rules for psa1\n");
    } else if (strcmp(cfg.upftype,"psa2")==0){
        init_test_psa2(bpf_obj);
        printf("Succeed to init test rules for psa2\n");
    } else {
        printf("upf type is not supported\n");
        return EXIT_FAIL;
    }
    // init_test_ulcl(bpf_obj);
	// printf("Succeed to init test rules for ulcl\n");

	printf("Initialization Succeed on %s\n", cfg.ifname);

	printf("Keep the process running\n");
	key_t sem_key=ftok("/home",0x22);
    int sem_id=semget(sem_key,1,IPC_CREAT);
    int shmid=my_shmmem_open("/",10*1024*1024,0);
	void *addr=shmat(shmid,NULL,0);
	int interval = 2;
	while (1){
		sleep(interval);
		check_rules(bpf_obj,sem_id,addr);
		printf("2 seconds have passed\n");
	}

	// sleep(interval);
	// check_rules(bpf_obj,sem_id,addr);
	// printf("2 seconds have passed\n");

	shmdt(addr);

	// printf("Press Ctrl+C to stop and detach the XDP program\n");
    // pause();
	
    return EXIT_OK;
}
