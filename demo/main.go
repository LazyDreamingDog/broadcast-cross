package main

import (
	"broadcast-cross/broadcaster"
	"broadcast-cross/common"
	"broadcast-cross/gateway/bubi"
	"broadcast-cross/gateway/chainmaker"
	"broadcast-cross/gateway/ethereum"
	"broadcast-cross/gateway/fabric"
	"broadcast-cross/gateway/fisco"
	"broadcast-cross/gateway/haihe"
	"broadcast-cross/simulation"
	"fmt"
	"time"
)

const (
	ASSET_X         = "AssetX"
	INITIAL_SUPPLY  = uint64(10000)
	TRANSFER_AMOUNT = uint64(100)
)

func main() {
	fmt.Println("===========================================")
	fmt.Println("  Broadcast Cross-Chain Demo")
	fmt.Println("===========================================")

	// 1. 启动广播器
	common.LogInfo("Demo", "Step 1: Starting Broadcaster...")
	bc := broadcaster.NewBroadcaster("127.0.0.1", 36055)
	if err := bc.Start(); err != nil {
		common.LogError("Demo", "Failed to start broadcaster", err)
		return
	}
	time.Sleep(500 * time.Millisecond)
	fmt.Println()

	// 2. 创建并配置所有链
	common.LogInfo("Demo", "Step 2: Configuring 6 blockchains...")
	chains := []*common.ChainConfig{
		{ChainID: 12018, ChainName: "Ethereum", RPCURL: "http://localhost:8545", GatewayIP: "127.0.0.1", GatewayPort: 9081},
		{ChainID: 13018, ChainName: "ChainMaker", RPCURL: "http://localhost:12301", GatewayIP: "127.0.0.1", GatewayPort: 9082},
		{ChainID: 14018, ChainName: "Bubi", RPCURL: "http://localhost:16002", GatewayIP: "127.0.0.1", GatewayPort: 9083},
		{ChainID: 15018, ChainName: "H2Chain", RPCURL: "http://localhost:8888", GatewayIP: "127.0.0.1", GatewayPort: 9084},
		{ChainID: 16018, ChainName: "Fabric", RPCURL: "http://localhost:7051", GatewayIP: "127.0.0.1", GatewayPort: 9085},
		{ChainID: 17018, ChainName: "FISCO-BCOS", RPCURL: "http://localhost:8170", GatewayIP: "127.0.0.1", GatewayPort: 9086},
	}
	fmt.Println()

	// 3. 启动所有网关
	common.LogInfo("Demo", "Step 3: Starting 6 Gateways...")
	broadcasterAddr := "127.0.0.1:36055"

	gw1 := ethereum.NewEthereumGateway(chains[0], broadcasterAddr)
	gw2 := chainmaker.NewChainMakerGateway(chains[1], broadcasterAddr)
	gw3 := bubi.NewBubiGateway(chains[2], broadcasterAddr)
	gw4 := haihe.NewHaiHeGateway(chains[3], broadcasterAddr)
	gw5 := fabric.NewFabricGateway(chains[4], broadcasterAddr)
	gw6 := fisco.NewFiscoGateway(chains[5], broadcasterAddr)

	// 使用切片存储所有gateway的BaseGateway指针
	type GatewayWrapper struct {
		Chain   *simulation.MockChain
		ChainID int
		Start   func() error
	}

	gateways := []*GatewayWrapper{
		{Chain: gw1.Chain, ChainID: gw1.GetChainID(), Start: gw1.Start},
		{Chain: gw2.Chain, ChainID: gw2.GetChainID(), Start: gw2.Start},
		{Chain: gw3.Chain, ChainID: gw3.GetChainID(), Start: gw3.Start},
		{Chain: gw4.Chain, ChainID: gw4.GetChainID(), Start: gw4.Start},
		{Chain: gw5.Chain, ChainID: gw5.GetChainID(), Start: gw5.Start},
		{Chain: gw6.Chain, ChainID: gw6.GetChainID(), Start: gw6.Start},
	}

	for _, gw := range gateways {
		if err := gw.Start(); err != nil {
			common.LogError("Demo", "Failed to start gateway", err)
			return
		}
		time.Sleep(300 * time.Millisecond)
	}

	time.Sleep(1 * time.Second)
	fmt.Println()

	// 4. 在所有链上发行资产X
	common.LogInfo("Demo", "Step 4: Issuing Asset X on all 6 chains...")
	for _, gw := range gateways {
		owner := fmt.Sprintf("0x%d000000000000000000000000000000000000001", gw.ChainID)
		if err := gw.Chain.IssueAsset(ASSET_X, INITIAL_SUPPLY, owner); err != nil {
			common.LogError("Demo", "Failed to issue asset", err)
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Println()

	// 5. 执行跨链转账示例
	common.LogInfo("Demo", "Step 5: Executing cross-chain transfers...")
	fmt.Println("\nDemo Scenario: Each chain transfers 100 AssetX to the next chain")
	fmt.Println("  Chain 1 (Ethereum) -> Chain 2 (ChainMaker)")
	fmt.Println("  Chain 2 (ChainMaker) -> Chain 3 (Bubi)")
	fmt.Println("  Chain 3 (Bubi) -> Chain 4 (HaiHe)")
	fmt.Println("  Chain 4 (HaiHe) -> Chain 5 (Fabric)")
	fmt.Println("  Chain 5 (Fabric) -> Chain 6 (FISCO-BCOS)")
	fmt.Println("  Chain 6 (FISCO-BCOS) -> Chain 1 (Ethereum)")
	fmt.Println()

	time.Sleep(1 * time.Second)

	// 执行转账
	transfers := []struct {
		sourceChain int
		targetChain int
	}{
		{1, 2}, // Ethereum -> ChainMaker
		{2, 3}, // ChainMaker -> Bubi
		{3, 4}, // Bubi -> HaiHe
		{4, 5}, // HaiHe -> Fabric
		{5, 6}, // Fabric -> FISCO-BCOS
		{6, 1}, // FISCO-BCOS -> Ethereum
	}

	for _, transfer := range transfers {
		sourceGW := gateways[transfer.sourceChain-1]
		sender := fmt.Sprintf("0x%d000000000000000000000000000000000000001", transfer.sourceChain)
		receiver := fmt.Sprintf("0x%d000000000000000000000000000000000000001", transfer.targetChain)

		common.LogInfo("Demo", fmt.Sprintf("Transferring from %s to %s...",
			common.GetChainName(transfer.sourceChain), common.GetChainName(transfer.targetChain)))

		txHash, err := sourceGW.Chain.LockAsset(ASSET_X, sender, receiver, TRANSFER_AMOUNT, transfer.targetChain)
		if err != nil {
			common.LogError("Demo", "Failed to lock asset", err)
			continue
		}

		fmt.Printf("  Transaction Hash: %s\n", txHash)
		time.Sleep(1 * time.Second)
	}

	// 等待跨链消息处理
	time.Sleep(3 * time.Second)
	fmt.Println()

	// 6. 显示最终状态
	common.LogInfo("Demo", "Step 6: Final balances on all chains...")
	fmt.Println()

	for _, gw := range gateways {
		gw.Chain.PrintAssetSummary()
	}

	// 7. 统计信息
	fmt.Println("===========================================")
	fmt.Println("  Demo Summary")
	fmt.Println("===========================================")
	fmt.Printf("Total Gateways Registered: %d\n", bc.GetGatewayCount())
	fmt.Printf("Total Cross-Chain Transfers: %d\n", len(transfers))
	fmt.Println("\n✅ Broadcast cross-chain demo completed successfully!")
	fmt.Println("===========================================")
}
