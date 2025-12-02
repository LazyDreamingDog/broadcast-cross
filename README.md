# Broadcast Cross-Chain Interoperability System

基于广播模式的跨链互通系统，支持6种区块链系统（以太坊、长安链、布比链、海河智链、Fabric、FISCO BCOS）之间的资产跨链转移。

## 系统架构

```
┌─────────────────────────────────────────────────────────────┐
│                      Broadcaster (广播器)                     │
│                    127.0.0.1:38088                          │
│  - Gateway Registration (网关注册)                           │
│  - Message Broadcasting (消息广播)                           │
└─────────────────────────────────────────────────────────────┘
                           │
          ┌────────────────┼────────────────┐
          │                │                │
    ┌─────▼─────┐    ┌────▼─────┐    ┌────▼─────┐
    │ Ethereum  │    │ChainMaker│    │   Bubi   │
    │  Gateway  │    │  Gateway │    │  Gateway │
    │  :9081    │    │  :9082   │    │  :9083   │
    └───────────┘    └──────────┘    └──────────┘
          │                │                │
    ┌─────▼─────┐    ┌────▼─────┐    ┌────▼─────┐
    │ H2Chain   │    │  Fabric  │    │FISCO-BCOS│
    │  Gateway  │    │  Gateway │    │  Gateway │
    │  :9084    │    │  :9085   │    │  :9086   │
    └───────────┘    └──────────┘    └──────────┘
```

## 核心特性

- ✅ **广播模式**: 网关无需知道目标网关地址，由广播器统一管理和分发消息
- ✅ **六链支持**: 支持以太坊、长安链、布比链、海河智链、Fabric、FISCO BCOS
- ✅ **模拟区块链**: 完整的模拟链实现，包含资产发行、转账、锁定/解锁机制
- ✅ **交易哈希**: 基于SHA256的唯一交易哈希生成
- ✅ **事件驱动**: 链上事件自动触发跨链消息
- ✅ **HTTP API**: RESTful接口用于网关注册和消息传递

## 目录结构

```
boradcast-cross/
├── broadcaster/          # 广播器实现
│   ├── server.go        # 广播服务器
│   └── main.go          # 广播器启动程序
├── gateway/             # 网关实现
│   ├── base/           # 基础网关
│   ├── ethereum/       # 以太坊网关
│   ├── chainmaker/     # 长安链网关
│   ├── bubi/           # 布比链网关
│   ├── haihe/          # 海河智链网关
│   ├── fabric/         # Fabric网关
│   └── fisco/          # FISCO BCOS网关
├── simulation/          # 模拟区块链
│   └── chain.go        # 模拟链实现
├── common/              # 公共组件
│   ├── types.go        # 数据类型定义
│   └── utils.go        # 工具函数
├── config/              # 配置文件
│   └── chains.yaml     # 链配置
├── demo/                # 演示程序
│   └── main.go         # 完整演示
├── go.mod               # Go模块定义
└── README.md            # 本文档
```

## 快速开始

### 1. 安装依赖

```bash
cd /home/xwk/cross-chain/CIPS-Gemini/boradcast-cross
go mod tidy
```

### 2. 运行演示程序

```bash
go run demo/main.go
```

演示程序将：
1. 启动广播器
2. 启动6个区块链网关
3. 在所有链上发行资产X（初始供应量10000）
4. 执行跨链转账（每条链向下一条链转移100个AssetX）
5. 显示最终余额

### 3. 单独运行广播器

```bash
go run broadcaster/main.go
```

## 工作流程

### 跨链转账流程

1. **资产锁定**: 源链用户发起跨链转账，资产在源链被锁定
2. **事件触发**: 源链触发跨链事件，放入事件队列
3. **网关监听**: 源链网关监听到事件，构造跨链消息
4. **发送广播器**: 网关将消息发送到广播器
5. **广播分发**: 广播器根据目标链ID将消息发送给对应网关
6. **资产解锁**: 目标链网关接收消息，在目标链上解锁/铸造资产
7. **转账完成**: 生成目标链交易哈希，跨链转账完成

### 网关注册流程

1. 网关启动，读取配置（链ID、地址等）
2. 向广播器发送注册请求（POST /register）
3. 广播器记录网关信息（链ID -> 网关地址映射）
4. 网关开始监听链上事件

## API文档

### 广播器API

#### 注册网关
```http
POST http://127.0.0.1:38088/register
Content-Type: application/json

{
  "chain_id": 12018,
  "chain_name": "Ethereum",
  "address": "127.0.0.1:9081"
}
```

#### 广播消息
```http
POST http://127.0.0.1:38088/broadcast
Content-Type: application/json

{
  "target_chain_id": 13018,
  "message": {
    "message_id": "uuid",
    "source_chain_id": 12018,
    "target_chain_id": 13018,
    "asset_type": "AssetX",
    "amount": 100,
    "sender": "0x1...",
    "receiver": "0x2...",
    "tx_hash": "hash...",
    "timestamp": "2025-12-02T00:00:00Z"
  }
}
```

#### 查看所有网关
```http
GET http://127.0.0.1:38088/gateways
```

### 网关API

#### 接收跨链消息
```http
POST http://127.0.0.1:9081/receive
Content-Type: application/json

{
  "message_id": "uuid",
  "source_chain_id": 13018,
  "target_chain_id": 12018,
  "asset_type": "AssetX",
  "amount": 100,
  "sender": "0x2...",
  "receiver": "0x1...",
  "tx_hash": "hash..."
}
```

#### 查询余额
```http
GET http://127.0.0.1:9081/balance/AssetX/0x1000000000000000000000000000000000000001
```

## 配置说明

### chains.yaml

```yaml
chains:
  - chain_id: 12018           # 链ID（唯一）
    chain_name: "Ethereum"    # 链名称
    rpc_url: "http://..."     # RPC地址（预留）
    gateway_ip: "127.0.0.1"   # 网关IP
    gateway_port: 9081        # 网关端口

broadcaster:
  ip: "127.0.0.1"             # 广播器IP
  port: 38088                 # 广播器端口
```

## 链ID映射

| Chain ID | 链名称 | 网关端口 |
|----------|--------|---------|
| 12018 | Ethereum | 9081 |
| 13018 | ChainMaker | 9082 |
| 14018 | Bubi | 9083 |
| 15018 | H2Chain | 9084 |
| 16018 | Fabric | 9085 |
| 17018 | FISCO-BCOS | 9086 |

## 技术栈

- **语言**: Go 1.21+
- **Web框架**: Gin (HTTP服务)
- **配置**: YAML
- **哈希**: SHA256
- **UUID**: Google UUID

## 测试说明

当前版本使用模拟区块链进行测试，不与真实区块链交互。所有操作都在内存中完成：

- ✅ 模拟资产发行
- ✅ 模拟余额管理
- ✅ 生成真实格式的交易哈希
- ✅ 模拟跨链锁定/解锁机制
- ✅ 事件队列和监听机制
- ✅ 增强的日志输出（包含Chain ID）

### 快速测试

使用统一测试工具:

```bash
# 1. 初始化资产
go run test/test.go prepare

# 2. 执行跨链转账测试
go run test/test.go test -source ethereum -target chainmaker -amount 100
```

详细的测试流程请参考:
- [TESTING.md](TESTING.md) - 完整测试指南

## TODO

1. **真实链集成**: 与真实区块链节点交互
2. **持久化**: 添加数据库存储交易记录
3. **安全性**: 添加签名验证、加密通信

