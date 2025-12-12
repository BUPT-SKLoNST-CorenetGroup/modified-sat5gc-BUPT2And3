#!/bin/bash

# Notion：该脚本请放置根目录执行，修改目录
# LOG_DIR="/home/ubuntu/upf/sat5gc_log"
# root="/home/ubuntu/upf/sat5gc_total"
root=$(pwd)
LOG_DIR="$(pwd)/sat5gc_log_separation"

if [ -d ${LOG_DIR} ]; then
    rm ${LOG_DIR}/*
else
    mkdir -p ${LOG_DIR}
fi

EX2="sudo"
EX3="sudo ip netns exec ns3"
EX4="sudo ip netns exec ns4"
EX5="sudo ip netns exec ns5"
EX6="sudo ip netns exec ns6"
EX7="sudo ip netns exec ns7"

N9_LOCAL_1="10.100.100.101"
N9_REMOTE_1="10.100.100.102"

N9_LOCAL_2="10.110.110.101"
N9_REMOTE_2="10.110.110.102"

N6_LOCAL_1="20.20.20.1"
N6_REMOTE_1="20.20.20.2"

N6_LOCAL_2="20.20.0.10"
N6_REMOTE_2="20.20.0.11"

N6_LOCAL_3="20.20.10.1"
N6_REMOTE_3="20.20.10.2"

# sudo ip netns add ns2
sudo ip netns add ns3
sudo ip netns add ns4
sudo ip netns add ns5
sudo ip netns add ns6
sudo ip netns add ns7

${EX2} ip link add veth9 type veth peer name veth10
${EX2} ip link set veth9 up
${EX2} ip addr add ${N9_LOCAL_1}/24 dev veth9
${EX2} ip link set veth10 netns ns3
${EX2} ip link add veth5 type veth peer name veth6
${EX2} ip link set veth5 up
${EX2} ip addr add ${N9_LOCAL_2}/24 dev veth5
${EX2} ip link set veth6 netns ns5
${EX2} ip link add veth11 type veth peer name veth12
${EX2} ip link set veth11 up
${EX2} ip addr add ${N6_LOCAL_3}/24 dev veth11
${EX2} ip link set veth12 netns ns7


${EX3} ip link set veth10 up
${EX3} ip addr add ${N9_REMOTE_1}/24 dev veth10
${EX3} ip link add veth3 type veth peer name veth4
${EX3} ip link set veth3 up
${EX3} ip addr add ${N6_LOCAL_1}/24 dev veth3
${EX3} ip link set veth4 netns ns4

${EX4} ip link set veth4 up
${EX4} ip addr add ${N6_REMOTE_1}/24 dev veth4

${EX5} ip link set veth6 up
${EX5} ip addr add ${N9_REMOTE_2}/24 dev veth6
${EX5} ip link add veth7 type veth peer name veth8
${EX5} ip link set veth7 up
${EX5} ip addr add ${N6_LOCAL_2}/24 dev veth7
${EX5} ip link set veth8 netns ns6

${EX6} ip link set veth8 up
${EX6} ip addr add ${N6_REMOTE_2}/24 dev veth8

${EX7} ip link set veth12 up
${EX7} ip addr add ${N6_REMOTE_3}/24 dev veth12

${EX3} ip r add 60.60.0.0/24 via ${N9_LOCAL_1} dev veth10
${EX4} ip r add 60.60.0.0/24 via ${N6_LOCAL_1} dev veth4
${EX5} ip r add 60.60.0.0/24 via ${N9_LOCAL_2} dev veth6
${EX6} ip r add 60.60.0.0/24 via ${N6_LOCAL_2} dev veth8
${EX7} ip r add 60.60.0.0/24 via ${N6_LOCAL_3} dev veth12

cd $root
cd modified_sat5gc_separation/skl6g/nf_services/amf/namf_communication
export CGO_CFLAGS="-fcommon"
# nohup sudo ip netns exec ns2 /usr/local/go/bin/go run skl6g/nf_services/amf/namf_communication/namf_communication.go >${LOG_DIR}/amf.log 2>&1 &
# nohup /usr/local/go/bin/go run skl6g/nf_services/amf/namf_communication/namf_communication.go >${LOG_DIR}/amf.log 2>&1 &
nohup sudo ./namf_communication >${LOG_DIR}/amf.log 2>&1 &
echo "amf started"
cd $root
cd modified_sat5gc_separation/skl6g/nf_services/smf/nsmf_pdusession
nohup sudo ./nsmf_pdusession >${LOG_DIR}/smf.log 2>&1 &
echo "smf started"
cd $root
cd upf-pfcp-server
# go build
nohup sudo ./upf-pfcp-server >${LOG_DIR}/upf_pfcp_server.log 2>&1 &
echo "pfcp server started"
sleep 5s
# cd $root
# ./ueransim_up.sh ${LOG_DIR}
# echo "ueransim setup"
# sleep 10s

cd $root
cd upf-xdp-separation/src/bpf
nohup sudo ./xdp_loader --dev eth0 --force --skb-mode --upftype ulcl --progsec xdp_entry_point >${LOG_DIR}/xdp_veth1.log 2>&1 &
nohup sudo ./xdp_loader --dev veth9 --force --skb-mode --upftype ulcl --progsec xdp_entry_point >${LOG_DIR}/xdp_veth9.log 2>&1 &
nohup sudo ./xdp_loader --dev veth5 --force --skb-mode --upftype ulcl --progsec xdp_entry_point >${LOG_DIR}/xdp_veth5.log 2>&1 &
nohup sudo ip netns exec ns3 ./xdp_loader --dev veth10 --force --skb-mode --upftype psa1 --progsec xdp_PSA1_entry_point >${LOG_DIR}/xdp_veth10.log 2>&1 &
nohup sudo ip netns exec ns3 ./xdp_loader --dev veth3 --force --skb-mode --upftype psa1 --progsec xdp_PSA1_entry_point >${LOG_DIR}/xdp_veth3.log 2>&1 &
nohup sudo ip netns exec ns5 ./xdp_loader --dev veth6 --force --skb-mode --upftype psa2 --progsec xdp_PSA2_entry_point >${LOG_DIR}/xdp_veth6.log 2>&1 &
nohup sudo ip netns exec ns5 ./xdp_loader --dev veth7 --force --skb-mode --upftype psa2 --progsec xdp_PSA2_entry_point >${LOG_DIR}/xdp_veth7.log 2>&1 &
nohup sudo ./xdp_loader --dev veth11 --force --skb-mode --upftype ulcl --progsec xdp_entry_point >${LOG_DIR}/xdp_veth11.log 2>&1 &

nohup sudo cat /sys/kernel/debug/tracing/trace_pipe > ${LOG_DIR}/trace_pipe.out 2>&1 &
nohup sudo tcpdump -i eth0 -w ${LOG_DIR}/eth0.pcap udp > ${LOG_DIR}/eth0.out 2>&1 &

# ping -I uesimtun0 20.20.20.2 > ${LOG_DIR}/upf.out

