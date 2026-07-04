package tspl

import (
	"psdk/frame/device/adapter/basic"
	"psdk/fruits/tspl/types"
)

// GenericTSPL 通用TSPL实现
type GenericTSPL struct {
	*BasicTSPL
}

// NewGenericTSPL 创建新的通用TSPL实例
func NewGenericTSPL(device basic.ConnectedDevice) *GenericTSPL {
	return &GenericTSPL{
		BasicTSPL: NewBasicTSPL(device, types.Generic),
	}
}
