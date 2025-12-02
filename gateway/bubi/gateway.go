package bubi

import (
	"broadcast-cross/common"
	"broadcast-cross/gateway/base"
)

// BubiGateway 布比链网关
type BubiGateway struct {
	*base.BaseGateway
}

// NewBubiGateway 创建布比链网关
func NewBubiGateway(config *common.ChainConfig, broadcasterAddr string) *BubiGateway {
	return &BubiGateway{
		BaseGateway: base.NewBaseGateway(config, broadcasterAddr),
	}
}
