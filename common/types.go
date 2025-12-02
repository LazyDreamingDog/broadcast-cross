package common

import "time"

// ChainConfig 链配置信息
type ChainConfig struct {
	ChainID   int    `yaml:"chain_id" json:"chain_id"`
	ChainName string `yaml:"chain_name" json:"chain_name"`
	RPCURL    string `yaml:"rpc_url" json:"rpc_url"`
	GatewayIP string `yaml:"gateway_ip" json:"gateway_ip"`
	GatewayPort int  `yaml:"gateway_port" json:"gateway_port"`
}

// GatewayAddress 获取网关完整地址
func (c *ChainConfig) GatewayAddress() string {
	return c.GatewayIP + ":" + string(rune(c.GatewayPort))
}

// CrossChainMessage 跨链消息结构
type CrossChainMessage struct {
	MessageID      string    `json:"message_id"`      // 消息唯一ID
	SourceChainID  int       `json:"source_chain_id"` // 源链ID
	TargetChainID  int       `json:"target_chain_id"` // 目标链ID
	AssetType      string    `json:"asset_type"`      // 资产类型
	Amount         uint64    `json:"amount"`          // 转账数量
	Sender         string    `json:"sender"`          // 发送方地址
	Receiver       string    `json:"receiver"`        // 接收方地址
	TxHash         string    `json:"tx_hash"`         // 源链交易哈希
	Timestamp      time.Time `json:"timestamp"`       // 时间戳
	Nonce          uint64    `json:"nonce"`           // 防重放随机数
	Status         string    `json:"status"`          // 消息状态: pending, processing, completed, failed
}

// GatewayInfo 网关注册信息
type GatewayInfo struct {
	ChainID   int       `json:"chain_id"`   // 链ID
	ChainName string    `json:"chain_name"` // 链名称
	Address   string    `json:"address"`    // 网关地址 (IP:Port)
	Status    string    `json:"status"`     // 状态: active, inactive
	RegisterTime time.Time `json:"register_time"` // 注册时间
	LastHeartbeat time.Time `json:"last_heartbeat"` // 最后心跳时间
}

// BroadcastMessage 广播消息封装
type BroadcastMessage struct {
	FromChainID int               `json:"from_chain_id"` // 消息来源链ID
	ToChainID   int               `json:"to_chain_id"`   // 目标链ID (0表示广播给所有链)
	Message     CrossChainMessage `json:"message"`       // 跨链消息
	Timestamp   time.Time         `json:"timestamp"`     // 广播时间戳
}

// RegisterRequest 网关注册请求
type RegisterRequest struct {
	ChainID   int    `json:"chain_id"`
	ChainName string `json:"chain_name"`
	Address   string `json:"address"`
}

// RegisterResponse 网关注册响应
type RegisterResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	GatewayCount int `json:"gateway_count"` // 当前注册的网关数量
}

// BroadcastRequest 广播请求
type BroadcastRequest struct {
	TargetChainID int               `json:"target_chain_id"` // 目标链ID
	Message       CrossChainMessage `json:"message"`         // 跨链消息
}

// BroadcastResponse 广播响应
type BroadcastResponse struct {
	Success       bool   `json:"success"`
	Message       string `json:"message"`
	BroadcastCount int   `json:"broadcast_count"` // 广播到的网关数量
}

// AssetInfo 资产信息
type AssetInfo struct {
	AssetType     string            `json:"asset_type"`     // 资产类型
	TotalSupply   uint64            `json:"total_supply"`   // 总供应量
	Balances      map[string]uint64 `json:"balances"`       // 地址余额映射
	LockedAmount  uint64            `json:"locked_amount"`  // 锁定的跨链资产数量
}

// Transaction 交易信息
type Transaction struct {
	TxHash    string    `json:"tx_hash"`    // 交易哈希
	From      string    `json:"from"`       // 发送方
	To        string    `json:"to"`         // 接收方
	AssetType string    `json:"asset_type"` // 资产类型
	Amount    uint64    `json:"amount"`     // 数量
	TxType    string    `json:"tx_type"`    // 交易类型: transfer, lock, unlock
	Timestamp time.Time `json:"timestamp"`  // 时间戳
	ChainID   int       `json:"chain_id"`   // 所属链ID
}
