package wifi

import (
	"psdk/frame/device/adapter/basic"
	"psdk/fruits/wifi/types"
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
