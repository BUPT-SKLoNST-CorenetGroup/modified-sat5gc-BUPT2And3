#!/bin/bash 
echo "############## Cleaning netns ##############"

sudo ip netns del ns3

# sudo ip netns exec ns4 ip link del veth4
sudo ip netns del ns4

sudo ip netns del ns5

# sudo ip netns exec ns6 ip link del veth8
sudo ip netns del ns6
sudo ip netns del ns7