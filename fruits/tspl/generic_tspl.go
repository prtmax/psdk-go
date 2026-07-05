package tspl

import (
	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	"github.com/prtmax/psdk-go/fruits/tspl/types"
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
