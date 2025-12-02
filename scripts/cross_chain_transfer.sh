#!/bin/bash

# 跨链转账测试脚本
# 用法: ./cross_chain_transfer.sh <source_chain> <target_chain>
# 例如: ./cross_chain_transfer.sh ethereum chainmaker

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# 参数检查
if [ $# -lt 2 ]; then
    echo "Usage: $0 <source_chain> <target_chain>"
    echo "Example: $0 ethereum chainmaker"
    echo ""
    echo "Available chains: ethereum, chainmaker, bubi, h2chain, fabric, fisco"
    echo "Amount will be randomly generated (100-1000, multiples of 100)"
    exit 1
fi

SOURCE_CHAIN="$1"
TARGET_CHAIN="$2"

# 自动生成随机金额（100-1000的100的倍数）
# 生成1-10之间的随机数，然后乘以100
RANDOM_MULTIPLIER=$((RANDOM % 10 + 1))
AMOUNT=$((RANDOM_MULTIPLIER * 100))

echo "============================================"
echo "  Cross-Chain Transfer Test"
echo "============================================"
echo "Source Chain: $SOURCE_CHAIN"
echo "Target Chain: $TARGET_CHAIN"
echo "Amount: $AMOUNT (randomly generated)"
echo "============================================"
echo ""

# 执行跨链转账
cd "$PROJECT_ROOT"
go run test/test.go test/common.go test \
    -source="$SOURCE_CHAIN" \
    -target="$TARGET_CHAIN" \
    -amount="$AMOUNT"


