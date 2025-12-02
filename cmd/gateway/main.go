package main

import (
	"broadcast-cross/common"
	"broadcast-cross/gateway/bubi"
	"broadcast-cross/gateway/chainmaker"
	"broadcast-cross/gateway/ethereum"
	"broadcast-cross/gateway/fabric"
	"broadcast-cross/gateway/fisco"
	"broadcast-cross/gateway/haihe"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// 解析命令行参数
	chainID := flag.Int("chain-id", 0, "Chain ID")
	chainName := flag.String("chain-name", "", "Chain Name")
	gatewayIP := flag.String("gateway-ip", "127.0.0.1", "Gateway IP address")
	gatewayPort := flag.Int("gateway-port", 0, "Gateway port")
	broadcasterAddr := flag.String("broadcaster", "127.0.0.1:38088", "Broadcaster address")
	rpcURL := flag.String("rpc-url", "", "Chain RPC URL (optional)")

	flag.Parse()

	// 验证必要参数
	if *chainID == 0 || *chainName == "" || *gatewayPort == 0 {
		fmt.Println("Error: Missing required parameters")
		fmt.Println("Usage:")
		flag.PrintDefaults()
		os.Exit(1)
	}

	// 设置默认RPC URL
	if *rpcURL == "" {
		rpcURLMap := map[int]string{
			12018: "http://localhost:8545",
			13018: "http://localhost:12301",
			14018: "http://localhost:16002",
			15018: "http://localhost:8888",
			16018: "http://localhost:7051",
			17018: "http://localhost:8170",
		}
		if url, ok := rpcURLMap[*chainID]; ok {
			*rpcURL = url
		} else {
			*rpcURL = fmt.Sprintf("http://localhost:%d", *chainID)
		}
	}

	// 创建链配置
	chainConfig := &common.ChainConfig{
		ChainID:     *chainID,
		ChainName:   *chainName,
		RPCURL:      *rpcURL,
		GatewayIP:   *gatewayIP,
		GatewayPort: *gatewayPort,
	}

	// 根据链名创建对应的网关
	var gateway interface {
		Start() error
	}

	switch *chainName {
	case "Ethereum":
		gateway = ethereum.NewEthereumGateway(chainConfig, *broadcasterAddr)
	case "ChainMaker":
		gateway = chainmaker.NewChainMakerGateway(chainConfig, *broadcasterAddr)
	case "Bubi":
		gateway = bubi.NewBubiGateway(chainConfig, *broadcasterAddr)
	case "H2Chain":
		gateway = haihe.NewHaiHeGateway(chainConfig, *broadcasterAddr)
	case "Fabric":
		gateway = fabric.NewFabricGateway(chainConfig, *broadcasterAddr)
	case "FISCO-BCOS":
		gateway = fisco.NewFiscoGateway(chainConfig, *broadcasterAddr)
	default:
		common.LogError(*chainName, fmt.Sprintf("Unknown chain name: %s", *chainName), nil)
		os.Exit(1)
	}

	// 启动网关
	if err := gateway.Start(); err != nil {
		common.LogError(*chainName, "Failed to start gateway", err)
		os.Exit(1)
	}

	common.LogSuccess(*chainName, fmt.Sprintf("Gateway is running at %s:%d", *gatewayIP, *gatewayPort))
	fmt.Println("Press Ctrl+C to stop...")

	// 等待中断信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	common.LogInfo(*chainName, "Shutting down...")
}
