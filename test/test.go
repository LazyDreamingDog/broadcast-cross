package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// ANSI 颜色代码
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorCyan   = "\033[36m"
	ColorGray   = "\033[90m"
)

// 带颜色的日志函数
func LogInfo(msg string) {
	fmt.Printf("%s[INFO]%s %s %s\n", ColorBlue, ColorReset, time.Now().Format("15:04:05"), msg)
}

func LogSuccess(msg string) {
	fmt.Printf("%s[SUCCESS]%s %s %s\n", ColorGreen, ColorReset, time.Now().Format("15:04:05"), msg)
}

func LogWarning(msg string) {
	fmt.Printf("%s[WARNING]%s %s %s\n", ColorYellow, ColorReset, time.Now().Format("15:04:05"), msg)
}

func LogError(msg string) {
	fmt.Printf("%s[ERROR]%s %s %s\n", ColorRed, ColorReset, time.Now().Format("15:04:05"), msg)
}

func LogDebug(msg string) {
	fmt.Printf("%s[DEBUG]%s %s %s\n", ColorGray, ColorReset, time.Now().Format("15:04:05"), msg)
}

// ============================================================================
// Asset Initialization Functions (prepare)
// ============================================================================

func issueAsset(chainName string, gatewayPort int, chainID int, assetType string, totalSupply uint64) error {
	url := fmt.Sprintf("http://127.0.0.1:%d/issue", gatewayPort)

	owner := generateAddress(chainID, 1)

	requestBody := map[string]interface{}{
		"asset_type":   assetType,
		"total_supply": totalSupply,
		"owner":        owner,
	}

	jsonData, _ := json.Marshal(requestBody)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to issue asset on %s: %v", chainName, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to issue asset on %s, status: %d", chainName, resp.StatusCode)
	}

	fmt.Printf("✅ %s: Issued %d %s to %s\n", chainName, totalSupply, assetType, owner)
	return nil
}

func runPrepare(assetType string, totalSupply uint64) error {
	LogInfo("========================================")
	LogInfo("  Asset Initialization (prepare)")
	LogInfo("========================================")
	LogInfo(fmt.Sprintf("Asset Type: %s", assetType))
	LogInfo(fmt.Sprintf("Total Supply: %d", totalSupply))
	LogInfo("========================================")

	LogInfo("Initializing assets on all chains...")

	// 为所有链发行资产
	for chainKey, config := range chainConfigs {
		if err := issueAsset(config.ChainName, config.GatewayPort, config.ChainID, assetType, totalSupply); err != nil {
			return fmt.Errorf("error on %s: %v", chainKey, err)
		}
	}

	fmt.Println()
	LogSuccess("========================================")
	LogSuccess("✅ All assets initialized successfully!")
	LogSuccess("========================================")
	return nil
}

// ============================================================================
// Cross-Chain Transfer Functions (test)
// ============================================================================

func queryBalance(chainName string, gatewayPort int, assetType, address string) (uint64, error) {
	url := fmt.Sprintf("http://127.0.0.1:%d/balance", gatewayPort)

	requestBody := map[string]string{
		"asset_type": assetType,
		"address":    address,
	}

	jsonData, _ := json.Marshal(requestBody)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return 0, err
	}

	if balance, ok := result["balance"].(float64); ok {
		return uint64(balance), nil
	}

	return 0, fmt.Errorf("failed to get balance")
}

func crossChainTransfer(sourceChain, targetChain string, amount uint64) error {
	srcConfig, srcOk := chainConfigs[strings.ToLower(sourceChain)]
	tgtConfig, tgtOk := chainConfigs[strings.ToLower(targetChain)]

	if !srcOk || !tgtOk {
		return fmt.Errorf("invalid chain name")
	}

	assetType := "AssetX"
	senderAddr := generateAddress(srcConfig.ChainID, 1)
	receiverAddr := generateAddress(tgtConfig.ChainID, 1)

	fmt.Println()
	LogInfo("========================================")
	LogInfo("  Cross-Chain Transfer Test")
	LogInfo("========================================")
	LogInfo(fmt.Sprintf("Source Chain: %s (ChainID: %d)", srcConfig.ChainName, srcConfig.ChainID))
	LogInfo(fmt.Sprintf("Target Chain: %s (ChainID: %d)", tgtConfig.ChainName, tgtConfig.ChainID))
	LogInfo(fmt.Sprintf("Asset: %s", assetType))
	LogInfo(fmt.Sprintf("Amount: %d", amount))
	LogInfo(fmt.Sprintf("Sender: %s", senderAddr))
	LogInfo(fmt.Sprintf("Receiver: %s", receiverAddr))
	LogInfo("========================================")

	// 1. 查询跨链前余额
	LogInfo("📊 Step 1: Querying balances before transfer...")
	srcBalanceBefore, err := queryBalance(srcConfig.ChainName, srcConfig.GatewayPort, assetType, senderAddr)
	if err != nil {
		return fmt.Errorf("failed to query source balance: %v", err)
	}

	tgtBalanceBefore, err := queryBalance(tgtConfig.ChainName, tgtConfig.GatewayPort, assetType, receiverAddr)
	if err != nil {
		return fmt.Errorf("failed to query target balance: %v", err)
	}

	LogInfo(fmt.Sprintf("  %s - %s: %d", srcConfig.ChainName, senderAddr, srcBalanceBefore))
	LogInfo(fmt.Sprintf("  %s - %s: %d", tgtConfig.ChainName, receiverAddr, tgtBalanceBefore))

	// 2. 执行跨链转账
	LogInfo("🔄 Step 2: Initiating cross-chain transfer...")

	url := fmt.Sprintf("http://127.0.0.1:%d/lock", srcConfig.GatewayPort)
	requestBody := map[string]interface{}{
		"asset_type":      assetType,
		"from":            senderAddr,
		"to":              receiverAddr,
		"amount":          amount,
		"target_chain_id": tgtConfig.ChainID,
	}

	jsonData, _ := json.Marshal(requestBody)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to send lock request: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("failed to parse response: %v", err)
	}

	if txHash, ok := result["tx_hash"].(string); ok {
		LogSuccess(fmt.Sprintf("  ✅ Transaction created on %s", srcConfig.ChainName))
		LogInfo(fmt.Sprintf("  Transaction Hash: %s", txHash))
	} else if errMsg, ok := result["error"].(string); ok {
		return fmt.Errorf("transfer failed: %s", errMsg)
	}

	// 3. 等待跨链消息处理
	LogInfo("⏳ Step 3: Waiting for cross-chain message processing...")
	LogDebug("  (Waiting 3 seconds for message to be processed)")
	time.Sleep(3 * time.Second) // 真正等待3秒让跨链消息完成处理

	// 4. 查询跨链后余额
	LogInfo("📊 Step 4: Querying balances after transfer...")
	srcBalanceAfter, err := queryBalance(srcConfig.ChainName, srcConfig.GatewayPort, assetType, senderAddr)
	if err != nil {
		return fmt.Errorf("failed to query source balance: %v", err)
	}

	tgtBalanceAfter, err := queryBalance(tgtConfig.ChainName, tgtConfig.GatewayPort, assetType, receiverAddr)
	if err != nil {
		return fmt.Errorf("failed to query target balance: %v", err)
	}

	LogInfo(fmt.Sprintf("  %s - %s: %d (change: %d)", srcConfig.ChainName, senderAddr, srcBalanceAfter, int64(srcBalanceAfter)-int64(srcBalanceBefore)))
	LogInfo(fmt.Sprintf("  %s - %s: %d (change: +%d)", tgtConfig.ChainName, receiverAddr, tgtBalanceAfter, tgtBalanceAfter-tgtBalanceBefore))

	fmt.Println()
	LogSuccess("========================================")
	LogSuccess("  Transfer Summary")
	LogSuccess("========================================")
	LogSuccess(fmt.Sprintf("Source: %s decreased by %d", srcConfig.ChainName, srcBalanceBefore-srcBalanceAfter))
	LogSuccess(fmt.Sprintf("Target: %s increased by %d", tgtConfig.ChainName, tgtBalanceAfter-tgtBalanceBefore))
	LogSuccess("✅ Cross-chain transfer completed!")
	LogSuccess("========================================")

	return nil
}

func runTest(source, target string, amount uint64) error {
	if source == "" || target == "" || amount == 0 {
		return fmt.Errorf("missing required parameters: -source, -target, and -amount are required")
	}

	return crossChainTransfer(source, target, amount)
}

// ============================================================================
// Main Function
// ============================================================================

func main() {
	// Command selection
	if len(os.Args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  go run test/test.go prepare [-asset AssetX] [-supply 10000]")
		fmt.Println("  go run test/test.go test -source ethereum -target chainmaker -amount 100")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "prepare":
		// 资产初始化
		fs := flag.NewFlagSet("prepare", flag.ExitOnError)
		assetType := fs.String("asset", "AssetX", "Asset type name")
		totalSupply := fs.Uint64("supply", 10000, "Total supply")
		fs.Parse(os.Args[2:])

		if err := runPrepare(*assetType, *totalSupply); err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			os.Exit(1)
		}

	case "test":
		// 跨链转账测试
		fs := flag.NewFlagSet("test", flag.ExitOnError)
		source := fs.String("source", "", "Source chain name (ethereum, chainmaker, bubi, h2chain, fabric, fisco)")
		target := fs.String("target", "", "Target chain name")
		amount := fs.Uint64("amount", 0, "Transfer amount")
		fs.Parse(os.Args[2:])

		if err := runTest(*source, *target, *amount); err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			os.Exit(1)
		}

	default:
		fmt.Printf("Unknown command: %s\n", command)
		fmt.Println("Available commands: prepare, test")
		os.Exit(1)
	}
}
