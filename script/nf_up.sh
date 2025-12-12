#!/bin/bash
root="/home/user/sat5gc"
LOG_DIR="/home/user/sat5gc/sat5gc_log"

cd $root/modified_sat5gc/skl6g/nf_services/amf/namf_communication
nohup sudo ip netns exec ns2 ./namf_communication >${LOG_DIR}/amf.log 2>&1 &
# nohup sudo ip netns exec ns2 /usr/local/go/bin/go run skl6g/nf_services/amf/namf_communication/namf_communication.go
echo "amf started"
cd $root/modified_sat5gc/skl6g/nf_services/smf/nsmf_pdusession
nohup sudo ip netns exec ns2 ./nsmf_pdusession >${LOG_DIR}/smf.log 2>&1 &
echo "smf started"

cd $root
cd upf-pfcp-server
# go build
nohup sudo ip netns exec ns2 ./upf-pfcp-server >${LOG_DIR}/upf_pfcp_server.log 2>&1 &
echo "pfcp server started"
