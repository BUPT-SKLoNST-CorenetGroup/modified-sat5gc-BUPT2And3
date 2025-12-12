# UPF-XDP

## 1. 文件说明 

### 内核态

xdp_entry_kern.c: 收包，检查包头，确定是DL还是UL

xdp_upf_process_kern.c: 匹配pdr，根据far执行拆包和封包，改目的ip

### 用户态

xdp_loader.c: 加载内核态ebpf函数，添加测试用map

test_rules.c: 更新rules

### debug

在utils/logger.h中设置宏

## 2. 环境配置和编译

### 开发环境

> - OS: Ubuntu-20.04.1
> - Linux kernel: 5.15.0-41-generic
> - make -v: GNU Make 4.2.1
> - gcc version 9.4.0
> - clang version 10.0.0-4ubuntu1

### 环境配置

1. 前提，已经完成modified_sat5gc/sat5gc要求配置的所有环境，完成配置upf-pfcp-server。应有3个配置好的工程：modified_sat5gc（不能使用sat5gc）, UERANSIM, upf-pfcp-server

2. 参考xdp-tutorial配置xpd环境

> https://github.com/xdp-project/xdp-tutorial/blob/master/setup_dependencies.org

### 编译

~~~bash
cd src/bpf
make clean
make
~~~

## 3. 使用方法

在4个工程中，依次启动modified_sat5gc, upf-pfcp-server, UEREANSIM, upf-xdp

### 启动

1. 启动modified_sat5gc，见附录

2. 启动upf-pfcp-server，见附录

3. 启动UERANSIM，见附录

4. 配置虚拟网络环境

~~~bash
./ns-setup.sh
~~~

5. 加载xdp program

~~~bash
cd upf-xdp/src/bpf

sudo ip netns exec ns2 ./xdp_loader --dev veth1 --force --skb-mode --upftype ulcl --progsec xdp_entry_point
sudo ip netns exec ns2 ./xdp_loader --dev veth9 --force --skb-mode --upftype ulcl --progsec xdp_entry_point
sudo ip netns exec ns2 ./xdp_loader --dev veth5 --force --skb-mode --upftype ulcl --progsec xdp_entry_point
sudo ip netns exec ns3 ./xdp_loader --dev veth10 --force --skb-mode --upftype psa1 --progsec xdp_PSA1_entry_point
sudo ip netns exec ns3 ./xdp_loader --dev veth3 --force --skb-mode --upftype psa1 --progsec xdp_PSA1_entry_point
sudo ip netns exec ns5 ./xdp_loader --dev veth6 --force --skb-mode --upftype psa2 --progsec xdp_PSA2_entry_point
sudo ip netns exec ns5 ./xdp_loader --dev veth7 --force --skb-mode --upftype psa2 --progsec xdp_PSA2_entry_point

~~~

### 测试

1. UE PING DN

~~~bash
ping -I uesimtun0 20.20.20.2
ping -I uesimtun0 20.20.0.11
~~~

### 移除环境

1. 首先要移除modified_sat5gc/sat5gc的网络环境,见附录

2. 再移除upf-xdp的网络环境

~~~bash
./ns-remove.sh
~~~

### debug

在`src/bpf/utils/logger.h`中修改宏`DEBUG`

打印debug信息

~~~
sudo cat /sys/kernel/debug/tracing/trace_pipe
~~~

# 附录

## modified_sat5gc，upf-pfcp-server, UERANSIM启动过程

~~~bash
# modified_sat5gc
# 每次重启后需要重新安装gtp5g内核模块
cd ~/gtp5g
make
sudo make install

# 进入modified_sat5gc目录
cd modified_sat5gc

# 实验开始最先执行此脚本，用途是设定网络配置，以普通用户身份执行
./setup-link.sh

# 以下命令也可以在goland执行
# 启动AMF
sudo ip netns exec ns2 /usr/local/go/bin/go run skl6g/nf_services/amf/namf_communication/namf_communication.go

# 启动SMF
sudo ip netns exec ns2 /usr/local/go/bin/go run skl6g/nf_services/smf/nsmf_pdusession/nsmf_pdusession.go


# upf-pfcp-server
# 启动UPF
cd ~/upf-pfcp-server
go build
sudo ip netns exec ns2 ./upf-pfcp-server


# UERANSIM
# 启动UE和gNB
# 应预先安装好UERANSIM，并修改配置，官网有详细教程
cd ~/UERANSIM
sudo build/nr-gnb -c config/free5gc-gnb.yaml
sudo build/nr-ue -c config/free5gc-ue.yaml
~~~

## 移除modified_sat5gc/sat5gc环境

~~~bash
# 实验做完后执行remove-env.sh，用于删除网络环境
./remove-env.sh
~~~
