#!/bin/bash
echo "############## Cleaning ##############"
# sleep 1
# sudo killall -9 gtp5g-link
sleep 1

# sudo ip link del gtp5gtest
sudo ip link del veth0
sudo ip netns del ns2