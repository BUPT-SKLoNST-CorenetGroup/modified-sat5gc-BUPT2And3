#!/bin/bash
root="/home/user/sat5gc"
LOG_DIR="/home/user/sat5gc/sat5gc_log"

cd $root/upf-xdp/src/bpf

nohup sudo ip netns exec ns2 ./xdp_loader --dev veth1 --force --skb-mode --upftype ulcl --progsec xdp_entry_point >${LOG_DIR}/xdp_veth1.log 2>&1 &
nohup sudo ip netns exec ns2 ./xdp_loader --dev veth9 --force --skb-mode --upftype ulcl --progsec xdp_entry_point >${LOG_DIR}/xdp_veth9.log 2>&1 &
nohup sudo ip netns exec ns2 ./xdp_loader --dev veth5 --force --skb-mode --upftype ulcl --progsec xdp_entry_point >${LOG_DIR}/xdp_veth5.log 2>&1 &
nohup sudo ip netns exec ns3 ./xdp_loader --dev veth10 --force --skb-mode --upftype psa1 --progsec xdp_PSA1_entry_point >${LOG_DIR}/xdp_veth10.log 2>&1 &
nohup sudo ip netns exec ns3 ./xdp_loader --dev veth3 --force --skb-mode --upftype psa1 --progsec xdp_PSA1_entry_point >${LOG_DIR}/xdp_veth3.log 2>&1 &
nohup sudo ip netns exec ns5 ./xdp_loader --dev veth6 --force --skb-mode --upftype psa2 --progsec xdp_PSA2_entry_point >${LOG_DIR}/xdp_veth6.log 2>&1 &
nohup sudo ip netns exec ns5 ./xdp_loader --dev veth7 --force --skb-mode --upftype psa2 --progsec xdp_PSA2_entry_point >${LOG_DIR}/xdp_veth7.log 2>&1 &
nohup sudo ip netns exec ns2 ./xdp_loader --dev veth1 --force --skb-mode --upftype ulcl --progsec xdp_entry_point >${LOG_DIR}/xdp_veth1.log 2>&1 &
nohup sudo ip netns exec ns2 ./xdp_loader --dev veth11 --force --skb-mode --upftype ulcl --progsec xdp_entry_point >${LOG_DIR}/xdp_veth11.log 2>&1 &

