//go:build !windows

package manager

import (
	"github.com/prtmax/psdk-go/frame/device/bluetooth/types"
	"strings"
	"tinygo.org/x/bluetooth"
)

// TinyGo v0.12.0 exposes no characteristic flags on these hosts.
// Recognize the SDK printer endpoints and leave unknown flags unset.
func characteristicProperties(c bluetooth.DeviceCharacteristic) uint32 {
	switch {
	case strings.EqualFold(c.UUID().String(), types.CharacteristicRead):
		return propRead | propNotify
	case strings.EqualFold(c.UUID().String(), types.CharacteristicWrite):
		return propWriteWithoutResponse
	default:
		return 0
	}
}
