package fisco

import (
	"broadcast-cross/common"
	"broadcast-cross/gateway/base"
)

// FiscoGateway FISCO BCOS网关
type FiscoGateway struct {
	*base.BaseGateway
}

// NewFiscoGateway 创建FISCO BCOS网关
func NewFiscoGateway(config *common.ChainConfig, broadcasterAddr string) *FiscoGateway {
	return &FiscoGateway{
		BaseGateway: base.NewBaseGateway(config, broadcasterAddr),
	}
}
