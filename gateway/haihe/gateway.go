package haihe

import (
	"broadcast-cross/common"
	"broadcast-cross/gateway/base"
)

// HaiHeGateway 海河智链网关
type HaiHeGateway struct {
	*base.BaseGateway
}

// NewHaiHeGateway 创建海河智链网关
func NewHaiHeGateway(config *common.ChainConfig, broadcasterAddr string) *HaiHeGateway {
	return &HaiHeGateway{
		BaseGateway: base.NewBaseGateway(config, broadcasterAddr),
	}
}
