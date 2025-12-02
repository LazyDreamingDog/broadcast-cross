package fabric

import (
	"broadcast-cross/common"
	"broadcast-cross/gateway/base"
)

// FabricGateway Fabric网关
type FabricGateway struct {
	*base.BaseGateway
}

// NewFabricGateway 创建Fabric网关
func NewFabricGateway(config *common.ChainConfig, broadcasterAddr string) *FabricGateway {
	return &FabricGateway{
		BaseGateway: base.NewBaseGateway(config, broadcasterAddr),
	}
}
