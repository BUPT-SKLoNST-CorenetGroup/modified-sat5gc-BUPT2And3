#!/bin/bash

# modify this path
LIB_GTP5GNL_TOOLS=/home/ubuntu/libgtp5gnl/tools

NS2="ns2"
UE_IP=60.60.0.10
UE_CIDR=60.60.0.0/24
RAN_IP=10.200.200.10

EXEC_NS2="sudo ip netns exec ${NS2}"
UPF_IP=10.200.200.101
DN_IP=60.60.1.10

cd ${LIB_GTP5GNL_TOOLS}

${EXEC_NS2} ./gtp5g-tunnel add far gtp5gtest 1 --action 2
${EXEC_NS2} ./gtp5g-tunnel add far gtp5gtest 2 --action 2 --hdr-creation 0 1 ${RAN_IP} 2152
${EXEC_NS2} ./gtp5g-tunnel add pdr gtp5gtest 1 --pcd 1 --hdr-rm 0 --ue-ipv4 ${UE_IP} --f-teid 1 ${UPF_IP} --far-id 1
${EXEC_NS2} ./gtp5g-tunnel add pdr gtp5gtest 2 --pcd 2 --ue-ipv4 ${UE_IP} --far-id 2
${EXEC_NS2} ip r add ${UE_CIDR} dev gtp5gtest