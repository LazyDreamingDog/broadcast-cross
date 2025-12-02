package broadcaster

import (
	"broadcast-cross/common"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Broadcaster 广播器
type Broadcaster struct {
	Address  string
	Gateways map[int]*common.GatewayInfo // chainID -> GatewayInfo
	mu       sync.RWMutex
	router   *gin.Engine
}

// NewBroadcaster 创建广播器
func NewBroadcaster(ip string, port int) *Broadcaster {
	// 禁用Gin默认日志
	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard

	b := &Broadcaster{
		Address:  fmt.Sprintf("%s:%d", ip, port),
		Gateways: make(map[int]*common.GatewayInfo),
		router:   gin.Default(),
	}

	b.setupRoutes()
	return b
}

// setupRoutes 设置路由
func (b *Broadcaster) setupRoutes() {
	b.router.POST("/register", b.handleRegister)
	b.router.POST("/broadcast", b.handleBroadcast)
	b.router.POST("/heartbeat", b.handleHeartbeat)
	b.router.GET("/gateways", b.handleGetGateways)
	b.router.GET("/health", b.handleHealth)
}

// handleRegister 处理网关注册
func (b *Broadcaster) handleRegister(c *gin.Context) {
	var req common.RegisterRequest
	if err := c.BindJSON(&req); err != nil {
		common.LogError("Broadcaster", "Invalid registration request received", err)
		c.JSON(http.StatusBadRequest, common.RegisterResponse{
			Success: false,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	common.LogInfo("Broadcaster", fmt.Sprintf("Processing registration request for Chain ID: %d (%s) from %s",
		req.ChainID, req.ChainName, req.Address))

	b.mu.Lock()
	defer b.mu.Unlock()

	// 检查是否已注册
	if _, exists := b.Gateways[req.ChainID]; exists {
		// 更新地址
		b.Gateways[req.ChainID].Address = req.Address
		b.Gateways[req.ChainID].LastHeartbeat = time.Now()
		common.LogInfo("Broadcaster", fmt.Sprintf("Gateway updated: %s (Chain ID: %d) at %s",
			req.ChainName, req.ChainID, req.Address))
	} else {
		// 新注册
		b.Gateways[req.ChainID] = &common.GatewayInfo{
			ChainID:       req.ChainID,
			ChainName:     req.ChainName,
			Address:       req.Address,
			Status:        "active",
			RegisterTime:  time.Now(),
			LastHeartbeat: time.Now(),
		}
		common.LogSuccess("Broadcaster", fmt.Sprintf("New gateway registered: %s (Chain ID: %d) at %s, Total gateways: %d",
			req.ChainName, req.ChainID, req.Address, len(b.Gateways)))
	}

	c.JSON(http.StatusOK, common.RegisterResponse{
		Success:      true,
		Message:      "Registration successful",
		GatewayCount: len(b.Gateways),
	})
}

// handleBroadcast 处理广播请求
func (b *Broadcaster) handleBroadcast(c *gin.Context) {
	var req common.BroadcastRequest
	if err := c.BindJSON(&req); err != nil {
		common.LogError("Broadcaster", "Invalid broadcast request received", err)
		c.JSON(http.StatusBadRequest, common.BroadcastResponse{
			Success: false,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	// 记录接收到的跨链事件
	common.LogInfo("Broadcaster", fmt.Sprintf("📨 Received cross-chain lock event: Chain ID %d → Chain ID %d, Asset: %s, Amount: %d",
		req.Message.SourceChainID, req.TargetChainID, req.Message.AssetType, req.Message.Amount))

	b.mu.RLock()
	_, targetExists := b.Gateways[req.TargetChainID]
	sourceGateway, sourceExists := b.Gateways[req.Message.SourceChainID]
	allGateways := make(map[int]*common.GatewayInfo)
	for id, gw := range b.Gateways {
		allGateways[id] = gw
	}
	b.mu.RUnlock()

	if !targetExists {
		common.LogError("Broadcaster", fmt.Sprintf("Target Chain ID %d gateway not found in registry", req.TargetChainID), nil)
		c.JSON(http.StatusNotFound, common.BroadcastResponse{
			Success: false,
			Message: fmt.Sprintf("Target chain %d gateway not found", req.TargetChainID),
		})
		return
	}

	// 准备广播信息
	sourceChainName := "Unknown"
	if sourceExists {
		sourceChainName = sourceGateway.ChainName
	}

	common.LogInfo("Broadcaster", fmt.Sprintf("🔄 Broadcasting message from %s (Chain ID: %d) to all %d gateways...",
		sourceChainName, req.Message.SourceChainID, len(allGateways)))

	// 向所有网关广播
	successCount := 0
	rejectCount := 0

	for chainID, gateway := range allGateways {
		if chainID == req.Message.SourceChainID {
			// 跳过源链
			continue
		}

		err := b.sendToGateway(gateway, req.Message)
		if err != nil {
			common.LogError("Broadcaster", fmt.Sprintf("Failed to send to Chain ID %d (%s)", chainID, gateway.ChainName), err)
		} else if chainID == req.TargetChainID {
			// 目标链
			successCount++
			common.LogSuccess("Broadcaster", fmt.Sprintf("✅ Target chain %s (Chain ID: %d) accepted the message", gateway.ChainName, chainID))
		} else {
			// 非目标链 - 会被拒绝
			rejectCount++
			common.LogInfo("Broadcaster", fmt.Sprintf("↩️  Chain %s (Chain ID: %d) rejected (not target chain)", gateway.ChainName, chainID))
		}
	}

	common.LogSuccess("Broadcaster", fmt.Sprintf("📡 Broadcast complete: %d accepted, %d rejected", successCount, rejectCount))

	c.JSON(http.StatusOK, common.BroadcastResponse{
		Success:        true,
		Message:        fmt.Sprintf("Broadcast to %d gateway(s)", len(allGateways)-1),
		BroadcastCount: successCount + rejectCount,
	})
}

// sendToGateway 发送消息到指定网关
func (b *Broadcaster) sendToGateway(gateway *common.GatewayInfo, msg common.CrossChainMessage) error {
	url := fmt.Sprintf("http://%s/receive", gateway.Address)

	msgBytes, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(msgBytes))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("gateway returned status %d", resp.StatusCode)
	}

	return nil
}

// handleHeartbeat 处理心跳
func (b *Broadcaster) handleHeartbeat(c *gin.Context) {
	var req struct {
		ChainID int `json:"chain_id"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	if gateway, exists := b.Gateways[req.ChainID]; exists {
		gateway.LastHeartbeat = time.Now()
		gateway.Status = "active"
		common.LogInfo("Broadcaster", fmt.Sprintf("Heartbeat received from Chain ID: %d (%s)", gateway.ChainID, gateway.ChainName))
	} else {
		common.LogInfo("Broadcaster", fmt.Sprintf("Heartbeat received from unregistered Chain ID: %d", req.ChainID))
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// handleGetGateways 获取所有网关信息
func (b *Broadcaster) handleGetGateways(c *gin.Context) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	gateways := make([]*common.GatewayInfo, 0, len(b.Gateways))
	for _, gw := range b.Gateways {
		gateways = append(gateways, gw)
	}

	c.JSON(http.StatusOK, gin.H{
		"count":    len(gateways),
		"gateways": gateways,
	})
}

// handleHealth 健康检查
func (b *Broadcaster) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":        "healthy",
		"gateway_count": len(b.Gateways),
		"timestamp":     time.Now(),
	})
}

// Start 启动广播器
func (b *Broadcaster) Start() error {
	common.LogSuccess("Broadcaster", fmt.Sprintf("Starting broadcaster at %s", b.Address))

	go func() {
		if err := b.router.Run(b.Address); err != nil {
			common.LogError("Broadcaster", "Failed to start server", err)
		}
	}()

	// 等待服务器启动
	time.Sleep(500 * time.Millisecond)
	return nil
}

// GetGatewayCount 获取网关数量
func (b *Broadcaster) GetGatewayCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.Gateways)
}
