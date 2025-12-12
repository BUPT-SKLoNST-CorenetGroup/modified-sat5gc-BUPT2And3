#!/bin/bash

#LIB_GTP5GNL_TOOLS=../libgtp5gnl/tools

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

# make a soft link under home dir
# cd ${LIB_GTP5GNL_TOOLS}
# ${EXEC_NS2} ./gtp5g-link add gtp5gtest
