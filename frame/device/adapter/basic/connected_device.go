package basic

import "github.com/prtmax/psdk-go/frame/device/adapter/types"

// ConnectedDevice connected device interface
type ConnectedDevice interface {
	// Write data to connected device
	Write(data []byte) (types.WriteReporter, error)

	// Read data from connected device
	Read() ([]byte, error)

	// DeviceName get device name
	DeviceName() string

	// ConnectionState get connection state
	ConnectionState() string
}
