package pos

import (
	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	"github.com/prtmax/psdk-go/fruits/pos/types"
)

// GenericPOS 通用POS实现
type GenericPOS struct {
	*BasicPOS
}

// NewGenericPOS 创建新的通用POS实例
func NewGenericPOS(device basic.ConnectedDevice) *GenericPOS {
	return &GenericPOS{
		BasicPOS: NewBasicPOS(device, types.Generic),
	}
}
