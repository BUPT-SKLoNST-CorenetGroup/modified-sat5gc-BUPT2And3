#!/bin/bash
root="/home/user/sat5gc"
LOG_DIR="/home/user/sat5gc/sat5gc_log"

# if [ -d ${LOG_DIR} ]; then
#     rm ${LOG_DIR}/*
# else
#     mkdir -p ${LOG_DIR}
# fi

./set_ns.sh > ${LOG_DIR}/set_ns.log
echo "ns setup"
sleep 5s 

# nohup sudo ip netns exec ns2 tcpdump -i veth1 -w veth1.pcap 2>&1 &
# nohup sudo tcpdump -i uesimtun0 -w uesimtun0.pcap 2>&1 &
# nohup sudo ip netns exec ns2 tcpdump -i veth9 -w veth9.pcap 2>&1 &

./nf_up.sh ${LOG_DIR}
echo "nf setup"
sleep 5s

./ueransim_up.sh ${LOG_DIR}
echo "ueransim setup"
sleep 5s

./xdp_up_ulcl.sh ${LOG_DIR}
echo "xdp setup"
sleep 10s

nohup sudo cat /sys/kernel/debug/tracing/trace_pipe > ${LOG_DIR}/trace_pipe.out 2>&1 &

# nohup sudo ip netns exec ns2 tcpdump -i veth1 -w veth1.pcap 2>&1 &
# nohup sudo tcpdump -i uesimtun0 -w uesimtun0.pcap 2>&1 &
# nohup sudo ip netns exec ns2 tcpdump -i veth9 -w veth9.pcap 2>&1 &


# ping -I uesimtun0 20.20.20.2 > ${LOG_DIR}/upf.out
