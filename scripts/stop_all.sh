#!/bin/bash

# 停止所有进程（广播器和网关）

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
LOG_DIR="$PROJECT_ROOT/logs"

echo "Stopping all processes..."

kill_process() {
    local pid=$1
    local name=$2
    local pid_file=$3
    local log_file=$4

    if kill -0 "$pid" 2>/dev/null; then
        echo "Stopping $name (PID: $pid)..."
        kill "$pid"
        
        # Wait for process to exit
        for i in {1..5}; do
            if ! kill -0 "$pid" 2>/dev/null; then
                break
            fi
            sleep 1
        done

        # Force kill if still running
        if kill -0 "$pid" 2>/dev/null; then
            echo "$name (PID: $pid) did not stop, force killing..."
            kill -9 "$pid"
        fi
    else
        echo "$name (PID: $pid) is not running"
    fi

    # Remove PID file
    if [ -f "$pid_file" ]; then
        rm "$pid_file"
    fi

    # Remove Log file
    if [ -f "$log_file" ]; then
        echo "Removing log file: $log_file"
        rm "$log_file"
    fi
}

# 停止所有网关
for pid_file in "$LOG_DIR"/gateway_*.pid; do
    if [ -f "$pid_file" ]; then
        PID=$(cat "$pid_file")
        CHAIN_NAME=$(basename "$pid_file" .pid | sed 's/gateway_//')
        LOG_FILE="$LOG_DIR/gateway_${CHAIN_NAME}.log"
        
        kill_process "$PID" "$CHAIN_NAME Gateway" "$pid_file" "$LOG_FILE"
    fi
done

# 停止广播器
if [ -f "$LOG_DIR/broadcaster.pid" ]; then
    PID=$(cat "$LOG_DIR/broadcaster.pid")
    LOG_FILE="$LOG_DIR/broadcaster.log"
    kill_process "$PID" "Broadcaster" "$LOG_DIR/broadcaster.pid" "$LOG_FILE"
fi

# Safety net: Force kill any remaining processes by name
echo "Cleaning up any remaining processes..."
pkill -f "bin/gateway" && echo "Force killed remaining gateway processes"
pkill -f "bin/broadcaster" && echo "Force killed remaining broadcaster processes"

# Clean up any remaining pid/log files that might have been missed
rm -f "$LOG_DIR"/*.pid
rm -f "$LOG_DIR"/*.log

echo "All processes stopped and logs cleaned."
