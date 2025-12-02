package chainmaker

import (
	"broadcast-cross/common"
	"broadcast-cross/gateway/base"
)

// ChainMakerGateway 长安链网关
type ChainMakerGateway struct {
	*base.BaseGateway
}

// NewChainMakerGateway 创建长安链网关
func NewChainMakerGateway(config *common.ChainConfig, broadcasterAddr string) *ChainMakerGateway {
	return &ChainMakerGateway{
		BaseGateway: base.NewBaseGateway(config, broadcasterAddr),
	}
}
