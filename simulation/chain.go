package simulation

import (
	"broadcast-cross/common"
	"fmt"
	"sync"
	"time"
)

// MockChain 模拟区块链
type MockChain struct {
	ChainID      int
	ChainName    string
	Assets       map[string]*common.AssetInfo // 资产类型 -> 资产信息
	Transactions []common.Transaction         // 交易记录
	EventQueue   chan CrossChainEvent         // 跨链事件队列
	mu           sync.RWMutex
	nonce        uint64
}

// CrossChainEvent 跨链事件
type CrossChainEvent struct {
	ChainID       int
	AssetType     string
	Amount        uint64
	Sender        string
	Receiver      string
	TargetChainID int
	TxHash        string
	Timestamp     time.Time
}

// NewMockChain 创建模拟链
func NewMockChain(chainID int, chainName string) *MockChain {
	return &MockChain{
		ChainID:      chainID,
		ChainName:    chainName,
		Assets:       make(map[string]*common.AssetInfo),
		Transactions: make([]common.Transaction, 0),
		EventQueue:   make(chan CrossChainEvent, 100),
		nonce:        0,
	}
}

// IssueAsset 发行资产
func (mc *MockChain) IssueAsset(assetType string, totalSupply uint64, owner string) error {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	if _, exists := mc.Assets[assetType]; exists {
		return fmt.Errorf("asset %s already exists", assetType)
	}

	mc.Assets[assetType] = &common.AssetInfo{
		AssetType:    assetType,
		TotalSupply:  totalSupply,
		Balances:     make(map[string]uint64),
		LockedAmount: 0,
	}

	mc.Assets[assetType].Balances[owner] = totalSupply

	common.LogSuccess(mc.ChainName, fmt.Sprintf("Issued asset %s with total supply %d to %s",
		assetType, totalSupply, common.FormatAddress(owner)))

	return nil
}

// ResetAsset 重置资产（清除现有资产）
func (mc *MockChain) ResetAsset(assetType string) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	delete(mc.Assets, assetType)
	common.LogInfo(mc.ChainName, fmt.Sprintf("Reset asset %s", assetType))
}

// ClearAllAssets 清除所有资产
func (mc *MockChain) ClearAllAssets() {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.Assets = make(map[string]*common.AssetInfo)
	mc.Transactions = make([]common.Transaction, 0)
	mc.nonce = 0
	common.LogInfo(mc.ChainName, "Cleared all assets and reset chain state")
}

// GetBalance 获取余额
func (mc *MockChain) GetBalance(assetType, address string) uint64 {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	if asset, exists := mc.Assets[assetType]; exists {
		return asset.Balances[address]
	}
	return 0
}

// Transfer 链内转账
func (mc *MockChain) Transfer(assetType, from, to string, amount uint64) (string, error) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	asset, exists := mc.Assets[assetType]
	if !exists {
		return "", fmt.Errorf("asset %s not found", assetType)
	}

	if asset.Balances[from] < amount {
		return "", fmt.Errorf("insufficient balance: have %d, need %d", asset.Balances[from], amount)
	}

	mc.nonce++
	txHash := common.GenerateTxHash(mc.ChainID, time.Now(), mc.nonce, from, to, amount)

	asset.Balances[from] -= amount
	asset.Balances[to] += amount

	tx := common.Transaction{
		TxHash:    txHash,
		From:      from,
		To:        to,
		AssetType: assetType,
		Amount:    amount,
		TxType:    "transfer",
		Timestamp: time.Now(),
		ChainID:   mc.ChainID,
	}
	mc.Transactions = append(mc.Transactions, tx)

	common.LogInfo(mc.ChainName, fmt.Sprintf("Transfer: %s -> %s, amount: %d, tx: %s",
		common.FormatAddress(from), common.FormatAddress(to), amount, txHash))

	return txHash, nil
}

// LockAsset 锁定资产（跨链转出）
func (mc *MockChain) LockAsset(assetType, from, receiver string, amount uint64, targetChainID int) (string, error) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	asset, exists := mc.Assets[assetType]
	if !exists {
		return "", fmt.Errorf("asset %s not found", assetType)
	}

	if asset.Balances[from] < amount {
		return "", fmt.Errorf("insufficient balance: have %d, need %d", asset.Balances[from], amount)
	}

	mc.nonce++
	txHash := common.GenerateTxHash(mc.ChainID, time.Now(), mc.nonce, from, receiver, amount)

	asset.Balances[from] -= amount
	asset.LockedAmount += amount

	tx := common.Transaction{
		TxHash:    txHash,
		From:      from,
		To:        receiver,
		AssetType: assetType,
		Amount:    amount,
		TxType:    "lock",
		Timestamp: time.Now(),
		ChainID:   mc.ChainID,
	}
	mc.Transactions = append(mc.Transactions, tx)

	// 触发跨链事件
	event := CrossChainEvent{
		ChainID:       mc.ChainID,
		AssetType:     assetType,
		Amount:        amount,
		Sender:        from,
		Receiver:      receiver,
		TargetChainID: targetChainID,
		TxHash:        txHash,
		Timestamp:     time.Now(),
	}

	// 非阻塞发送事件
	select {
	case mc.EventQueue <- event:
		common.LogSuccess(mc.ChainName, fmt.Sprintf("Locked %d %s from %s, target chain: %s, tx: %s",
			amount, assetType, common.FormatAddress(from), common.GetChainName(targetChainID), txHash))
	default:
		common.LogError(mc.ChainName, "Event queue full", nil)
	}

	return txHash, nil
}

// UnlockAsset 解锁资产（跨链转入）
func (mc *MockChain) UnlockAsset(assetType, receiver string, amount uint64, sourceTxHash string) (string, error) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	asset, exists := mc.Assets[assetType]
	if !exists {
		return "", fmt.Errorf("asset %s not found", assetType)
	}

	mc.nonce++
	txHash := common.GenerateTxHash(mc.ChainID, time.Now(), mc.nonce, "CrossChain", receiver, amount)

	asset.Balances[receiver] += amount

	tx := common.Transaction{
		TxHash:    txHash,
		From:      "CrossChain-" + sourceTxHash[:8],
		To:        receiver,
		AssetType: assetType,
		Amount:    amount,
		TxType:    "unlock",
		Timestamp: time.Now(),
		ChainID:   mc.ChainID,
	}
	mc.Transactions = append(mc.Transactions, tx)

	common.LogSuccess(mc.ChainName, fmt.Sprintf("Unlocked %d %s to %s, tx: %s",
		amount, assetType, common.FormatAddress(receiver), txHash))

	return txHash, nil
}

// GetAssetInfo 获取资产信息
func (mc *MockChain) GetAssetInfo(assetType string) (*common.AssetInfo, error) {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	if asset, exists := mc.Assets[assetType]; exists {
		return asset, nil
	}
	return nil, fmt.Errorf("asset %s not found", assetType)
}

// PrintAssetSummary 打印资产摘要
func (mc *MockChain) PrintAssetSummary() {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	fmt.Printf("\n=== %s (Chain ID: %d) Asset Summary ===\n", mc.ChainName, mc.ChainID)
	for assetType, asset := range mc.Assets {
		fmt.Printf("Asset: %s\n", assetType)
		fmt.Printf("  Total Supply: %d\n", asset.TotalSupply)
		fmt.Printf("  Locked Amount: %d\n", asset.LockedAmount)
		fmt.Printf("  Balances:\n")
		for addr, balance := range asset.Balances {
			if balance > 0 {
				fmt.Printf("    %s: %d\n", common.FormatAddress(addr), balance)
			}
		}
	}
	fmt.Printf("  Total Transactions: %d\n", len(mc.Transactions))
	fmt.Println()
}
