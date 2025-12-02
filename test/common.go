package main

import "fmt"

// 链配置映射
var chainConfigs = map[string]struct {
	ChainID     int
	ChainName   string
	GatewayPort int
}{
	"ethereum":   {12018, "Ethereum", 9081},
	"chainmaker": {13018, "ChainMaker", 9082},
	"bubi":       {14018, "Bubi", 9083},
	"h2chain":    {15018, "H2Chain", 9084},
	"fabric":     {16018, "Fabric", 9085},
	"fisco":      {17018, "FISCO-BCOS", 9086},
}

// 固定的6个链地址哈希 - 更真实的以太坊地址格式
var chainAddresses = map[int]string{
	12018: "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",  // Ethereum
	13018: "0x8f3Cf7ad23Cd3CaDbD9735AFf958023239c6A063", // ChainMaker
	14018: "0x2791Bca1f2de4661ED88A30C99A7a9449Aa84174", // Bubi
	15018: "0xc2132D05D31c914a87C6611C10748AEb04B58e8F", // H2Chain
	16018: "0x1BFD67037B42Cf73acF2047067bd4F2C47D9BfD6", // Fabric
	17018: "0x7ceB23fD6bC0adD59E62ac25578270cFf1b9f619", // FISCO-BCOS
}

// 生成地址 - 返回固定哈希地址
func generateAddress(chainID int, addressNum int) string {
	if addr, ok := chainAddresses[chainID]; ok {
		return addr
	}
	// 兜底: 如果找不到预定义地址
	return fmt.Sprintf("0x%040d", chainID)
}
