#!/bin/bash

NS2="ns2"
UE_IP=60.60.0.10
UE_CIDR=60.60.0.0/24
RAN_IP=10.200.200.10

EXEC_NS2="sudo ip netns exec ${NS2}"
UPF_IP=10.200.200.101
DN_IP=60.60.1.10

# Setup network namespace
sudo ip netns add ${NS2}

# Setup RAN part
sudo ip link add veth0 type veth peer name veth1
sudo ip link set veth0 up
sudo ip addr add ${RAN_IP}/24 dev veth0
sudo ip link set veth1 netns ${NS2}

# Setup UPF part
${EXEC_NS2} ip link set lo up
${EXEC_NS2} ip link set veth1 up
${EXEC_NS2} ip addr add ${DN_IP} dev lo
${EXEC_NS2} ip addr add 127.0.0.8/8 dev lo
${EXEC_NS2} ip addr add ${UPF_IP}/24 dev veth1


EX2="sudo ip netns exec ns2"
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
