#!/bin/bash

REMOTE_IP="192.168.1.2"
LOCAL_IP="192.168.1.1"
PGCTRL="/proc/net/pktgen/pgctrl"

# Flush previous tc rules
sudo ip netns exec ns3 tc qdisc del dev veth0 clsact 2>/dev/null

# Attach a BPF action to the ingress qdisc
sudo ip netns exec ns3 tc qdisc add dev veth0 clsact

# Attach the XDP program to the ingress hook
sudo ip netns exec ns3 tc filter add dev veth0 ingress bpf obj xdp_test_data.o section xdp

# Start sending packets
echo "Sending packets..."
sudo ip netns exec ns3 ping -c 10 $REMOTE_IP

# Remove XDP program from the ingress hook
sudo ip netns exec ns3 tc filter del dev veth0 ingress

# Print XDP program output (for debugging)
echo "XDP Program Output:"
sudo ip netns exec ns3 dmesg | grep XDP

