#!/bin/bash 
echo "############## Cleaning netns ##############"

sudo ip netns exec ns3 ip link del veth4
sudo ip netns del ns3