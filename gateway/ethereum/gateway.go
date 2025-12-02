package ethereum

import (
	"broadcast-cross/common"
	"broadcast-cross/gateway/base"
)

// EthereumGateway 以太坊网关
type EthereumGateway struct {
	*base.BaseGateway
}

// NewEthereumGateway 创建以太坊网关
func NewEthereumGateway(config *common.ChainConfig, broadcasterAddr string) *EthereumGateway {
	return &EthereumGateway{
		BaseGateway: base.NewBaseGateway(config, broadcasterAddr),
	}
}
