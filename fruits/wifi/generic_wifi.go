package wifi

import (
	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	"github.com/prtmax/psdk-go/fruits/wifi/types"
)

// GenericWIFI 通用WiFi实现
type GenericWIFI struct {
	*BasicWIFI
}

// NewGenericWIFI 创建新的通用WiFi实例
func NewGenericWIFI(device basic.ConnectedDevice) *GenericWIFI {
	return &GenericWIFI{
		BasicWIFI: NewBasicWIFI(device, types.Generic),
	}
}
