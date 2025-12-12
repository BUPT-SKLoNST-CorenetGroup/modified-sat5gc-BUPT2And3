#!/bin/bash
EX2="sudo ip netns exec ns2"
EX3="sudo ip netns exec ns3"

N6_LOCAL="20.20.20.1"
N6_REMOTE="20.20.20.2"

# ns2 already exists
# sudo ip netns add ns2
sudo ip netns add ns3

${EX2} ip link add veth3 type veth peer name veth4
${EX2} ip link set veth3 up
${EX2} ip addr add ${N6_LOCAL}/24 dev veth3
${EX2} ip link set veth4 netns ns3

${EX3} ip link set veth4 up
${EX3} ip addr add ${N6_REMOTE}/24 dev veth4

${EX3} ip r add 60.60.0.0/24 via ${N6_LOCAL} dev veth4
