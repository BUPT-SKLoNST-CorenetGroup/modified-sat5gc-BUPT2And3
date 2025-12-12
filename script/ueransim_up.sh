#!/bin/bash

root="/home/user/sat5gc"
LOG_DIR="/home/user/sat5gc/sat5gc_log"

cd $root/UERANSIM
# echo "Building gnb"
nohup sudo build/nr-gnb -c config/free5gc-gnb.yaml >${LOG_DIR}/ueransim_gnb.log 2>&1 &
# echo "gnb has been built"
# echo "Building ue"
nohup sudo build/nr-ue -c config/free5gc-ue.yaml > ${LOG_DIR}/ueransim_ue.log 2>&1 &
