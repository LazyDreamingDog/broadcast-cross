package base

import (
	"broadcast-cross/common"
	"broadcast-cross/simulation"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// IGateway 网关接口
type IGateway interface {
	RegisterToBroadcaster() error
	SendMessage(msg common.CrossChainMessage) error
	ReceiveMessage(msg common.CrossChainMessage) error
	MonitorChain()
	Start() error
	GetChainID() int
}

// BaseGateway 网关基础实现
type BaseGateway struct {
	Config          *common.ChainConfig
	BroadcasterAddr string
	Chain           *simulation.MockChain
	MessageQueue    chan common.CrossChainMessage
	router          *gin.Engine
	running         bool
}

// NewBaseGateway 创建基础网关
func NewBaseGateway(config *common.ChainConfig, broadcasterAddr string) *BaseGateway {
	// 禁用Gin默认日志
	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard

	gw := &BaseGateway{
		Config:          config,
		BroadcasterAddr: broadcasterAddr,
		Chain:           simulation.NewMockChain(config.ChainID, config.ChainName),
		MessageQueue:    make(chan common.CrossChainMessage, 100),
		router:          gin.Default(),
		running:         false,
	}

	gw.setupRoutes()
	return gw
}

// setupRoutes 设置路由
func (gw *BaseGateway) setupRoutes() {
	gw.router.POST("/receive", gw.handleReceive)
	gw.router.GET("/health", gw.handleHealth)
	gw.router.GET("/balance/:asset/:address", gw.handleGetBalance)
	gw.router.POST("/balance", gw.handleGetBalancePost)
	gw.router.POST("/lock", gw.handleLockAsset)
	gw.router.POST("/issue", gw.handleIssueAsset)
}

// handleReceive 处理接收跨链消息
func (gw *BaseGateway) handleReceive(c *gin.Context) {
	var msg common.CrossChainMessage
	if err := c.BindJSON(&msg); err != nil {
		common.LogError(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Invalid message format received", gw.Config.ChainID), err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid message"})
		return
	}

	// 先记录收到消息（所有链都会记录）
	common.LogInfo(gw.Config.ChainName, fmt.Sprintf("📨 Chain ID %d: Received cross-chain message from Chain ID %d, Asset: %s, Amount: %d, Target: Chain ID %d",
		gw.Config.ChainID, msg.SourceChainID, msg.AssetType, msg.Amount, msg.TargetChainID))

	// 检查消息是否是发给自己的
	if msg.TargetChainID != gw.Config.ChainID {
		common.LogWarning(gw.Config.ChainName, fmt.Sprintf("↩️  Chain ID %d: Rejected cross-chain message for Chain ID %d (not my target)",
			gw.Config.ChainID, msg.TargetChainID))
		c.JSON(http.StatusOK, gin.H{
			"message": "Not my target chain, rejected",
			"reason":  fmt.Sprintf("This chain (%d) is not the target (%d)", gw.Config.ChainID, msg.TargetChainID),
		})
		return
	}

	// 处理消息
	if err := gw.ReceiveMessage(msg); err != nil {
		common.LogError(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Failed to process message", gw.Config.ChainID), err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	common.LogSuccess(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Message processed successfully", gw.Config.ChainID))
	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

// handleHealth 健康检查
func (gw *BaseGateway) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":     "healthy",
		"chain_id":   gw.Config.ChainID,
		"chain_name": gw.Config.ChainName,
		"timestamp":  time.Now(),
	})
}

// handleGetBalance 获取余额
func (gw *BaseGateway) handleGetBalance(c *gin.Context) {
	asset := c.Param("asset")
	address := c.Param("address")

	balance := gw.Chain.GetBalance(asset, address)

	c.JSON(http.StatusOK, gin.H{
		"asset":   asset,
		"address": address,
		"balance": balance,
	})
}

// handleGetBalancePost 获取余额（POST方式）
func (gw *BaseGateway) handleGetBalancePost(c *gin.Context) {
	var req struct {
		AssetType string `json:"asset_type"`
		Address   string `json:"address"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	balance := gw.Chain.GetBalance(req.AssetType, req.Address)

	c.JSON(http.StatusOK, gin.H{
		"asset_type": req.AssetType,
		"address":    req.Address,
		"balance":    balance,
	})
}

// handleLockAsset 锁定资产（触发跨链转账）
func (gw *BaseGateway) handleLockAsset(c *gin.Context) {
	var req struct {
		AssetType     string `json:"asset_type"`
		From          string `json:"from"`
		To            string `json:"to"`
		Amount        uint64 `json:"amount"`
		TargetChainID int    `json:"target_chain_id"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	common.LogInfo(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Initiating cross-chain transfer: %s -> Chain ID %d, Amount: %d %s",
		gw.Config.ChainID, common.FormatAddress(req.From), req.TargetChainID, req.Amount, req.AssetType))

	// 锁定资产
	txHash, err := gw.Chain.LockAsset(req.AssetType, req.From, req.To, req.Amount, req.TargetChainID)
	if err != nil {
		common.LogError(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Failed to lock asset", gw.Config.ChainID), err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	common.LogSuccess(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Asset locked successfully, TxHash: %s", gw.Config.ChainID, txHash))

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"tx_hash": txHash,
		"message": "Asset locked and cross-chain message sent",
	})
}

// handleIssueAsset 发行资产
func (gw *BaseGateway) handleIssueAsset(c *gin.Context) {
	var req struct {
		AssetType   string `json:"asset_type"`
		TotalSupply uint64 `json:"total_supply"`
		Owner       string `json:"owner"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	common.LogInfo(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Deploying asset contract and issuing %s with supply %d to %s",
		gw.Config.ChainID, req.AssetType, req.TotalSupply, common.FormatAddress(req.Owner)))

	// 发行资产 - 如果已存在则重新发行
	err := gw.Chain.IssueAsset(req.AssetType, req.TotalSupply, req.Owner)
	if err != nil {
		// 如果资产已存在，重置并重新发行
		if err.Error() == fmt.Sprintf("asset %s already exists", req.AssetType) {
			common.LogInfo(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Asset %s already exists, resetting and re-issuing to %s",
				gw.Config.ChainID, req.AssetType, common.FormatAddress(req.Owner)))

			// 重置资产并重新发行
			gw.Chain.ResetAsset(req.AssetType)
			err = gw.Chain.IssueAsset(req.AssetType, req.TotalSupply, req.Owner)
			if err != nil {
				common.LogError(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Failed to re-issue asset after reset", gw.Config.ChainID), err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			common.LogSuccess(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Asset %s reset and re-issued successfully", gw.Config.ChainID, req.AssetType))
			c.JSON(http.StatusOK, gin.H{
				"status":       "success",
				"asset_type":   req.AssetType,
				"total_supply": req.TotalSupply,
				"owner":        req.Owner,
				"message":      "Asset reset and re-issued successfully",
			})
			return
		}

		common.LogError(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Failed to issue asset", gw.Config.ChainID), err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":       "success",
		"asset_type":   req.AssetType,
		"total_supply": req.TotalSupply,
		"owner":        req.Owner,
		"message":      "Asset issued successfully",
	})
}

// RegisterToBroadcaster 向广播器注册
func (gw *BaseGateway) RegisterToBroadcaster() error {
	url := fmt.Sprintf("http://%s/register", gw.BroadcasterAddr)

	req := common.RegisterRequest{
		ChainID:   gw.Config.ChainID,
		ChainName: gw.Config.ChainName,
		Address:   fmt.Sprintf("%s:%d", gw.Config.GatewayIP, gw.Config.GatewayPort),
	}

	common.LogInfo(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Attempting to register with broadcaster at %s",
		gw.Config.ChainID, gw.BroadcasterAddr))

	reqBytes, err := json.Marshal(req)
	if err != nil {
		return err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(reqBytes))
	if err != nil {
		common.LogError(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Failed to connect to broadcaster", gw.Config.ChainID), err)
		return err
	}
	defer resp.Body.Close()

	var response common.RegisterResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return err
	}

	if !response.Success {
		return fmt.Errorf("registration failed: %s", response.Message)
	}

	common.LogSuccess(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Successfully registered to broadcaster, Total gateways: %d",
		gw.Config.ChainID, response.GatewayCount))
	return nil
}

// SendMessage 发送跨链消息到广播器
func (gw *BaseGateway) SendMessage(msg common.CrossChainMessage) error {
	url := fmt.Sprintf("http://%s/broadcast", gw.BroadcasterAddr)

	common.LogInfo(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Sending cross-chain message to broadcaster for Chain ID %d",
		gw.Config.ChainID, msg.TargetChainID))

	req := common.BroadcastRequest{
		TargetChainID: msg.TargetChainID,
		Message:       msg,
	}

	reqBytes, err := json.Marshal(req)
	if err != nil {
		return err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(reqBytes))
	if err != nil {
		common.LogError(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Failed to send message to broadcaster", gw.Config.ChainID), err)
		return err
	}
	defer resp.Body.Close()

	var response common.BroadcastResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return err
	}

	if !response.Success {
		return fmt.Errorf("broadcast failed: %s", response.Message)
	}

	common.LogInfo(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Message successfully sent to broadcaster", gw.Config.ChainID))
	return nil
}

// ReceiveMessage 接收并处理跨链消息
func (gw *BaseGateway) ReceiveMessage(msg common.CrossChainMessage) error {
	common.LogInfo(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Processing unlock for %d %s to address %s",
		gw.Config.ChainID, msg.Amount, msg.AssetType, common.FormatAddress(msg.Receiver)))

	// 在目标链上解锁资产
	txHash, err := gw.Chain.UnlockAsset(msg.AssetType, msg.Receiver, msg.Amount, msg.TxHash)
	if err != nil {
		common.LogError(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Failed to unlock asset", gw.Config.ChainID), err)
		return err
	}

	common.LogSuccess(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Cross-chain transfer completed: %d %s to %s, tx: %s",
		gw.Config.ChainID, msg.Amount, msg.AssetType, common.FormatAddress(msg.Receiver), txHash))

	return nil
}

// MonitorChain 监控链上事件
func (gw *BaseGateway) MonitorChain() {
	common.LogInfo(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Starting chain event monitor...", gw.Config.ChainID))

	for gw.running {
		select {
		case event := <-gw.Chain.EventQueue:
			common.LogInfo(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Lock event detected, Asset: %s, Amount: %d, Target Chain ID: %d",
				gw.Config.ChainID, event.AssetType, event.Amount, event.TargetChainID))

			// 构造跨链消息
			msg := common.CrossChainMessage{
				MessageID:     common.GenerateMessageID(),
				SourceChainID: event.ChainID,
				TargetChainID: event.TargetChainID,
				AssetType:     event.AssetType,
				Amount:        event.Amount,
				Sender:        event.Sender,
				Receiver:      event.Receiver,
				TxHash:        event.TxHash,
				Timestamp:     event.Timestamp,
				Nonce:         uint64(time.Now().UnixNano()),
				Status:        "pending",
			}

			// 发送到广播器
			if err := gw.SendMessage(msg); err != nil {
				common.LogError(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Failed to send message", gw.Config.ChainID), err)
			} else {
				common.LogSuccess(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Successfully sent cross-chain message to Chain ID %d via broadcaster",
					gw.Config.ChainID, event.TargetChainID))
			}
		case <-time.After(1 * time.Second):
			// 防止CPU占用过高
			continue
		}
	}
}

// Start 启动网关
func (gw *BaseGateway) Start() error {
	gw.running = true

	// 启动HTTP服务器
	addr := fmt.Sprintf("%s:%d", gw.Config.GatewayIP, gw.Config.GatewayPort)
	common.LogInfo(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Starting gateway server at %s", gw.Config.ChainID, addr))

	go func() {
		if err := gw.router.Run(addr); err != nil {
			common.LogError(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Failed to start gateway server", gw.Config.ChainID), err)
		}
	}()

	// 等待服务器启动
	time.Sleep(300 * time.Millisecond)
	common.LogSuccess(gw.Config.ChainName, fmt.Sprintf("Chain ID %d: Gateway server started successfully", gw.Config.ChainID))

	// 注册到广播器
	if err := gw.RegisterToBroadcaster(); err != nil {
		return err
	}

	// 启动链监控
	go gw.MonitorChain()

	return nil
}

// Stop 停止网关
func (gw *BaseGateway) Stop() {
	gw.running = false
	common.LogInfo(gw.Config.ChainName, "Gateway stopped")
}

// GetChainID 获取链ID
func (gw *BaseGateway) GetChainID() int {
	return gw.Config.ChainID
}
