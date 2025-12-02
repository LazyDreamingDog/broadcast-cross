#!/bin/bash

# 启动网关脚本 (使用编译后的二进制)

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
LOG_DIR="$PROJECT_ROOT/logs"
mkdir -p $LOG_DIR

GATEWAY_BIN="$PROJECT_ROOT/bin/gateway"
BROADCASTER_ADDR="127.0.0.1:38088"

# Check if binary exists
if [ ! -f "$GATEWAY_BIN" ]; then
    echo "Compiling gateway..."
    cd "$PROJECT_ROOT"
    go build -o bin/gateway cmd/gateway/main.go
    cd "$SCRIPT_DIR"
fi

echo "Starting 6 Gateways..."

# 1. Ethereum (12018)
nohup "$GATEWAY_BIN" --chain-id=12018 --chain-name="Ethereum" --gateway-ip="127.0.0.1" --gateway-port=9081 --broadcaster=$BROADCASTER_ADDR > "$LOG_DIR/gateway_Ethereum.log" 2>&1 &
echo $! > "$LOG_DIR/gateway_Ethereum.pid"
echo "Starting Ethereum Gateway (ChainID: 12018, Port: 9081)..."
echo "  - Ethereum Gateway started with PID: $!"

# 2. ChainMaker (13018)
nohup "$GATEWAY_BIN" --chain-id=13018 --chain-name="ChainMaker" --gateway-ip="127.0.0.1" --gateway-port=9082 --broadcaster=$BROADCASTER_ADDR > "$LOG_DIR/gateway_ChainMaker.log" 2>&1 &
echo $! > "$LOG_DIR/gateway_ChainMaker.pid"
echo "Starting ChainMaker Gateway (ChainID: 13018, Port: 9082)..."
echo "  - ChainMaker Gateway started with PID: $!"

# 3. Bubi (14018)
nohup "$GATEWAY_BIN" --chain-id=14018 --chain-name="Bubi" --gateway-ip="127.0.0.1" --gateway-port=9083 --broadcaster=$BROADCASTER_ADDR > "$LOG_DIR/gateway_Bubi.log" 2>&1 &
echo $! > "$LOG_DIR/gateway_Bubi.pid"
echo "Starting Bubi Gateway (ChainID: 14018, Port: 9083)..."
echo "  - Bubi Gateway started with PID: $!"

# 4. H2Chain (15018)
nohup "$GATEWAY_BIN" --chain-id=15018 --chain-name="H2Chain" --gateway-ip="127.0.0.1" --gateway-port=9084 --broadcaster=$BROADCASTER_ADDR > "$LOG_DIR/gateway_H2Chain.log" 2>&1 &
echo $! > "$LOG_DIR/gateway_H2Chain.pid"
echo "Starting H2Chain Gateway (ChainID: 15018, Port: 9084)..."
echo "  - H2Chain Gateway started with PID: $!"

# 5. Fabric (16018)
nohup "$GATEWAY_BIN" --chain-id=16018 --chain-name="Fabric" --gateway-ip="127.0.0.1" --gateway-port=9085 --broadcaster=$BROADCASTER_ADDR > "$LOG_DIR/gateway_Fabric.log" 2>&1 &
echo $! > "$LOG_DIR/gateway_Fabric.pid"
echo "Starting Fabric Gateway (ChainID: 16018, Port: 9085)..."
echo "  - Fabric Gateway started with PID: $!"

# 6. FISCO-BCOS (17018)
nohup "$GATEWAY_BIN" --chain-id=17018 --chain-name="FISCO-BCOS" --gateway-ip="127.0.0.1" --gateway-port=9086 --broadcaster=$BROADCASTER_ADDR > "$LOG_DIR/gateway_FISCO-BCOS.log" 2>&1 &
echo $! > "$LOG_DIR/gateway_FISCO-BCOS.pid"
echo "Starting FISCO-BCOS Gateway (ChainID: 17018, Port: 9086)..."
echo "  - FISCO-BCOS Gateway started with PID: $!"

echo ""
echo "All gateways started successfully!"
echo "Log files are in: $LOG_DIR"
