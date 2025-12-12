#!/bin/bash
# 单机部署脚本
LOG_DIR="$(pwd)/sat5gc_log"

# 解析命令行参数
while getopts ":o:m:up" opt; do
  case ${opt} in
    o )
      operation=$OPTARG
      ;;
    m )
      mode=$OPTARG
      ;;
    u )
      ulcl=true
      ;;
    p )
      perf=true
      ;;
    \? )
      echo "无效的参数: $OPTARG" 1>&2
      exit 1
      ;;
    : )
      echo "缺少参数值: $OPTARG" 1>&2
      exit 1
      ;;
  esac
done


# 检查必需的参数
if [ -z "$operation" ] || [ -z "$mode" ]; then
  echo "必须指定 -o operation 和 -m mode 参数"
  exit 1
fi

if [ "$operation" = "start" ] && [ "$mode" = "exec" ]; then
    if [ -d ${LOG_DIR} ]; then
        rm -r ${LOG_DIR}/*
    else
        mkdir -p ${LOG_DIR}
    fi
    if [ "$ulcl" = true ]; then
        echo "Starting for ulcl"
        sudo ./bootstrap_ulcl.sh
    else
        echo "Starting for no ulcl"
        sudo ./bootstrap.sh
    fi
    if [ "$perf" = true ]; then
        sudo ./performance.sh
    fi
elif [ "$operation" = "start" ] && [ "$mode" = "virt" ]; then
    if [ "$ulcl" = true ] && [ "$perf" = true ]; then
        echo "Virtually Starting for ulcl and perf"
        sudo docker run --privileged -v /sys/fs/bpf:/sys/fs/bpf -v /sys/kernel/debug:/sys/kernel/debug -it --name sat5gc sat5gc -o start -u -p
    elif [ "$perf" = true ]; then
        echo "Virtually Starting for no ulcl but perf"
        sudo docker run --privileged -v /sys/fs/bpf:/sys/fs/bpf -v /sys/kernel/debug:/sys/kernel/debug -it --name sat5gc sat5gc -o start -p
    else
        echo "Virtually Starting for no ulcl or perf"
        sudo docker run --privileged -v /sys/fs/bpf:/sys/fs/bpf -v /sys/kernel/debug:/sys/kernel/debug -it --name sat5gc sat5gc -o start
    fi

    # Keep the container running
    tail -f /dev/null
elif [ "$operation" = "stop" ] && [ "$mode" = "exec" ]; then
    sudo ./stop_ulcl.sh
    exit 0
elif [ "$operation" = "stop" ] && [ "$mode" = "virt" ]; then
    sudo docker stop sat5gc
    sudo docker rm sat5gc
else
    echo "无效的操作: $operation"
    exit 1
fi
