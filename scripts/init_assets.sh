#!/bin/bash

# 初始化资产脚本

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

ASSET_TYPE="${1:-AssetX}"
TOTAL_SUPPLY="${2:-10000}"

echo "========================================="
echo "  Asset Initialization"
echo "========================================="
echo "Asset Type: $ASSET_TYPE"
echo "Total Supply: $TOTAL_SUPPLY"
echo "========================================="
echo ""

cd "$PROJECT_ROOT"
go run test/test.go test/common.go prepare -asset="$ASSET_TYPE" -supply="$TOTAL_SUPPLY"

