#!/bin/bash
# LOG_DIR="/home/ubuntu/upf/sat5gc_log"

root="/home/user/sat5gc"
LOG_DIR="/home/user/sat5gc/sat5gc_log"
STOP_LOG="${LOG_DIR}/kill.log"

sudo ip link del veth0
sudo ip netns del ns2
sudo ip netns del ns3
sudo ip netns del ns4
sudo ip netns del ns5
sudo ip netns del ns6
sudo ip netns del ns7


# sudo ip link set dev ens33 xdp off

process_names=("nr" "xdp" "go" "upf" "amf" "smf" "trace")

for name in "${process_names[@]}"; do
    echo "Terminating processes with name: $name" >> "${STOP_LOG}"
    # Log the output of ps command to debug
    ps -a >> "${STOP_LOG}" 2>&1
    # Find and log the processes that match the name
    pids=$(ps -a | grep "$name" | grep -v grep | awk '{print $1}')
    echo "Found PIDs for $name: $pids" >> "${STOP_LOG}"

    if [ -n "$pids" ]; then
        echo "$pids" | xargs -I {} echo "Killing PID: {}" >> "${STOP_LOG}"
        echo "$pids" | xargs -I {} sudo kill -9 {} >> "${STOP_LOG}" 2>&1

        # Check if the process still exists
        sleep 1  # wait for a moment to let kill take effect
        remaining_pids=$(ps -a | grep "$name" | grep -v grep | awk '{print $1}')
        if [ -z "$remaining_pids" ]; then
            echo "Successfully terminated $name processes." >> "${STOP_LOG}"
        else
            echo "Failed to terminate $name processes. Remaining PIDs: $remaining_pids" >> "${STOP_LOG}"
        fi
    else
        echo "No $name processes found." >> "${STOP_LOG}"

    fi
done


pids=$(sudo lsof | grep trace_pipe | awk '{print $2}' | sort -u)

# 检查是否找到了进程ID
if [ -n "$pids" ]; then
    echo "Killing the following PIDs: $pids"
    echo "$pids" | xargs -r sudo kill -9
    echo "Processes using trace_pipe have been terminated."
else
    echo "No processes using trace_pipe found."
fi

cp -r $LOG_DIR ~/output/

