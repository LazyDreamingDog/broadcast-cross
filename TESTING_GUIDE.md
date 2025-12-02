# 跨链广播系统测试指南

## 快速开始

### 1. 启动系统

```bash
# 1. 启动广播器
./scripts/start_broadcaster.sh

# 2. 启动所有网关
./scripts/start_gateways.sh

# 等待所有服务启动完成（约5秒）
sleep 5
```

### 2. 初始化资产

```bash
# 在所有链上部署并发行AssetX资产（总供应量10000）
./scripts/init_assets.sh AssetX 10000
```

### 3. 执行跨链转账测试

```bash
# 从以太坊跨链转账到长安链（随机金额100-1000的100的倍数）
./scripts/cross_chain_transfer.sh ethereum chainmaker

# 或指定具体金额
./scripts/cross_chain_transfer.sh ethereum chainmaker 300
```

### 4. 查看日志

```bash
# 查看广播器日志
tail -f logs/broadcaster.log

# 查看特定链的网关日志
tail -f logs/gateway_Ethereum.log
tail -f logs/gateway_ChainMaker.log
```

### 5. 停止系统

```bash
./scripts/stop_all.sh
```

## 系统架构

### 组件

- **广播器 (Broadcaster)**: 运行在 `127.0.0.1:38088`
- **网关 (Gateways)**:
  - Ethereum: `127.0.0.1:9081`
  - ChainMaker: `127.0.0.1:9082`
  - Bubi: `127.0.0.1:9083`
  - H2Chain: `127.0.0.1:9084`
  - Fabric: `127.0.0.1:9085`
  - FISCO-BCOS: `127.0.0.1:9086`

### 跨链转账流程

1. **发起转账**: 调用源链网关的 `/lock` API
2. **锁定资产**: 源链上锁定指定数量的资产
3. **生成事件**: 源链生成跨链锁定事件并产生交易哈希
4. **网关监听**: 源链网关监听到事件
5. **发送消息**: 源链网关将跨链消息发送到广播器
6. **广播消息**: 广播器广播消息到所有网关
7. **过滤处理**: 各网关接收消息，只有目标链网关处理
8. **解锁资产**: 目标链网关在目标链上解锁资产给接收方

## API端点

### 网关API

#### 发行资产
```bash
POST http://127.0.0.1:9081/issue
Content-Type: application/json

{
  "asset_type": "AssetX",
  "total_supply": 10000,
  "owner": "0x1201800000000000000000000000000000000001"
}
```

#### 查询余额
```bash
POST http://127.0.0.1:9081/balance
Content-Type: application/json

{
  "asset_type": "AssetX",
  "address": "0x1201800000000000000000000000000000000001"
}
```

#### 锁定资产（跨链转账）
```bash
POST http://127.0.0.1:9081/lock
Content-Type: application/json

{
  "asset_type": "AssetX",
  "from": "0x1201800000000000000000000000000000000001",
  "to": "0x1301800000000000000000000000000000000001",
  "amount": 100,
  "target_chain_id": 13018
}
```

## 地址格式

使用以太坊标准地址格式：`0x` + 链ID(4位) + 地址编号(36位)

示例：
- Ethereum (12018): `0x1201800000000000000000000000000000000001`
- ChainMaker (13018): `0x1301800000000000000000000000000000000001`

## 日志输出

日志带有颜色区分：
- 🔵 **[INFO]**: 蓝色 - 一般信息
- 🟢 **[SUCCESS]**: 绿色 - 成功操作
- 🔴 **[ERROR]**: 红色 - 错误信息

所有日志保存在 `logs/` 目录下。

## 测试场景示例

### 场景1：以太坊 -> 长安链
```bash
./scripts/cross_chain_transfer.sh ethereum chainmaker 500
```

### 场景2：链式转账
```bash
# Ethereum -> ChainMaker
./scripts/cross_chain_transfer.sh ethereum chainmaker 200

# ChainMaker -> Bubi
./scripts/cross_chain_transfer.sh chainmaker bubi 100

# Bubi -> Fabric
./scripts/cross_chain_transfer.sh bubi fabric 300
```
