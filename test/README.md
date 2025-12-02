# 测试工具使用说明

## 快速使用

### 方法1: 直接使用Go命令

```bash
# 初始化资产 (prepare)
go run test/test.go test/common.go prepare -asset=AssetX -supply=10000

# 跨链转账测试 (test)
go run test/test.go test/common.go test -source=ethereum -target=chainmaker -amount=100
```

### 方法2: 使用Shell脚本(推荐)

```bash
# 初始化资产
./scripts/init_assets.sh [asset_type] [total_supply]
# 例如: ./scripts/init_assets.sh AssetX 10000

# 跨链转账测试
./scripts/cross_chain_transfer.sh <source_chain> <target_chain> [amount]
# 例如: ./scripts/cross_chain_transfer.sh ethereum chainmaker 100
```

## 支持的链名称

- `ethereum` - 以太坊 (Chain ID: 12018, Port: 9081)
- `chainmaker` - 长安链 (Chain ID: 13018, Port: 9082)
- `bubi` - 布比链 (Chain ID: 14018, Port: 9083)
- `h2chain` - 海河智链 (Chain ID: 15018, Port: 9084)
- `fabric` - Fabric (Chain ID: 16018, Port: 9085)
- `fisco` - FISCO-BCOS (Chain ID: 17018, Port: 9086)

## 固定地址哈希

每条链都有固定的测试地址哈希:

- Ethereum: `0x1234567890abcdef1234567890abcdef12345678`
- ChainMaker: `0x234567890abcdef1234567890abcdef123456789a`
- Bubi: `0x34567890abcdef1234567890abcdef123456789ab`
- H2Chain: `0x4567890abcdef1234567890abcdef123456789abc`
- Fabric: `0x567890abcdef1234567890abcdef123456789abcd`
- FISCO-BCOS: `0x67890abcdef1234567890abcdef123456789abcde`

## 完整测试流程

```bash
# 1. 启动广播器
go run broadcaster/main.go &

# 2. 启动所有网关
go run demo/main.go &

# 3. 等待启动完成
sleep 3

# 4. 初始化资产
./scripts/init_assets.sh

# 5. 执行跨链转账测试
./scripts/cross_chain_transfer.sh ethereum chainmaker 100
./scripts/cross_chain_transfer.sh chainmaker bubi 200
./scripts/cross_chain_transfer.sh bubi h2chain 150
```

## 修改说明

1. **fmt → log**: 所有测试输出使用log包，带时间戳，格式统一
2. **固定地址**: 每条链使用固定哈希地址，便于测试和验证
3. **脚本集成**: 测试命令集成到scripts目录的Shell脚本中
