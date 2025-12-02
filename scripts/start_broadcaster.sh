#!/bin/bash

# 启动广播器脚本 (使用编译后的二进制)

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
LOG_DIR="$PROJECT_ROOT/logs"
mkdir -p $LOG_DIR

BROADCASTER_PORT=38088
BROADCASTER_BIN="$PROJECT_ROOT/bin/broadcaster"

echo "Starting Broadcaster..."

# Check if binary exists
if [ ! -f "$BROADCASTER_BIN" ]; then
    echo "Compiling broadcaster..."
    cd "$PROJECT_ROOT"
    go build -o bin/broadcaster cmd/broadcaster/main.go
    cd "$SCRIPT_DIR"
fi

nohup "$BROADCASTER_BIN" > "$LOG_DIR/broadcaster.log" 2>&1 &
PID=$!
echo $PID > "$LOG_DIR/broadcaster.pid"

echo "Broadcaster started with PID: $PID"
echo "Broadcaster is running. Log file: $LOG_DIR/broadcaster.log"
