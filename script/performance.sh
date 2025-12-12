#!/bin/bash
root="/home/user/sat5gc"
LOG_DIR="/home/user/sat5gc/sat5gc_log"

sudo chmod +w $LOG_DIR
# 确保日志目录存在
mkdir -p $LOG_DIR

# # 安装工具
# sudo apt-get update
sudo apt-get install -y iperf sysstat

# 配置参数
UE_INTERFACE="uesimtun0" 
UE_IP="60.60.0.10" 

DN_INTERFACE="veth4" 
DN_NAMESPACE="ns4"
DN_IP="20.20.20.2"

DN_INTERFACE2="veth8" 
DN_NAMESPACE2="ns6"
DN_IP2="20.20.0.11"

DN_INTERFACE3="veth12" 
DN_NAMESPACE3="ns7"
DN_IP3="20.20.10.2"

# 开启 CPU 和内存监控
start_sar_monitoring() {
    sar -u 1 $DURATION > "$LOG_DIR/sar_cpu_bw_${1}.log" &
    SAR_PID_CPU=$!
    sar -r 1 $DURATION > "$LOG_DIR/sar_mem_bw_${1}.log" &
    SAR_PID_MEM=$!
}

# 等待 CPU 和内存监控结束
wait_for_sar() {
    wait $SAR_PID_CPU
    wait $SAR_PID_MEM
}

# 提取 CPU 和内存使用率
extract_cpu_mem_usage() {
    CPU_USAGE=$(grep 'Average' "$LOG_DIR/sar_cpu_bw_${1}.log" | awk '{print $3}')
    MEM_USAGE=$(grep 'Average' "$LOG_DIR/sar_mem_bw_${1}.log" | awk '{print $5}')
    echo "CPU Usage: $CPU_USAGE%" | tee -a "$LOG_DIR/results_${2}.log"
    echo "Memory Usage: $MEM_USAGE%" | tee -a "$LOG_DIR/results_${2}.log"
}

test_performance() {
    BANDWIDTH_LIST=("10M" "30M")

    DURATION=10
    IPERF_PORT=5201   
    # 启动 UPF 所在设备上的 iperf 服务器
    sudo ip netns exec $DN_NAMESPACE nohup iperf -s -u -B $DN_IP -p $IPERF_PORT -i 2 > "$LOG_DIR/iperf2_server.log" 2>&1 &

    # 遍历带宽列表进行测试
    for BW in "${BANDWIDTH_LIST[@]}"; do
        echo "===================================" | tee -a "$LOG_DIR/results_${1}.log"
        echo "Testing with bandwidth: $BW" | tee -a "$LOG_DIR/results_${1}.log"

        # 开启 CPU 和内存监控
        start_sar_monitoring $BW

        # iperf2 客户端发起带宽测试
        echo "Running iperf2 test..." | tee -a "$LOG_DIR/results_${1}.log"
        iperf -u -c $DN_IP -B $UE_IP -p $IPERF_PORT -t $DURATION -b $BW -i 2 > "$LOG_DIR/iperf2_bw_${BW}.log" &

        # ping 测试延迟，输出到文件
        PING_LOG="$LOG_DIR/ping_bw_${BW}.log"
        echo "Running ping test..." | tee -a "$LOG_DIR/results_${1}.log"
        ping -I $UE_INTERFACE $DN_IP -c 10 > "$PING_LOG"

        # 提取 iperf 服务器端的测试结果 (丢包率与抖动)
        SERVER_LOG="$LOG_DIR/iperf2_server.log"
        
        THROUGHPUT=$(grep -oP '\d+\.\d+ Mbits/sec' "$SERVER_LOG" | tail -n 1)
        JITTER=$(grep -oP '\K[\d.]+ ms' "$SERVER_LOG" | tail -n 1)
        
        # 提取丢包率
        LOSS_RATE=$(grep -oP '\(\K[\d.]+%' "$SERVER_LOG" | tail -n 1)

        # 输出到日志
        echo "Throughput: $THROUGHPUT" | tee -a "$LOG_DIR/results_${1}.log"
        echo "Jitter: $JITTER" | tee -a "$LOG_DIR/results_${1}.log"
        echo "Packet Loss Rate: $LOSS_RATE" | tee -a "$LOG_DIR/results_${1}.log"

        
        
        # 从文件中提取平均时延
        AVG_LATENCY=$(grep "rtt" "$PING_LOG" | awk -F'/' '{print $5}')
        echo "Average Latency: $AVG_LATENCY ms" | tee -a "$LOG_DIR/results_${1}.log"

        # 等待 sar 进程完成
        wait_for_sar
 
        extract_cpu_mem_usage $BW ${1}

        echo "Test completed for bandwidth: $BW" | tee -a "$LOG_DIR/results_${1}.log"
    done
}

### 1. 测量不同带宽下时延、抖动、丢包率
test_performance 1

### 2. 测量引入不同延迟的情况下吞吐量、抖动、丢包率
# for delay in 5ms 10ms; do
#     sudo tc qdisc add dev $UE_INTERFACE root netem delay $delay

#     test_performance 2_${delay}

#     # 移除延迟
#     sudo tc qdisc del dev $UE_INTERFACE root netem
# done

