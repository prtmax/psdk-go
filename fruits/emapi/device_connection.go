package emapi

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/prtmax/psdk-go/frame/device/adapter/types"
)

// ContextDevice is implemented by the SDK's Bluetooth connections. Reads
// must stop on ctx cancellation instead of leaving a pending consumer.
type ContextDevice interface {
	WriteContext(context.Context, []byte) (types.WriteReporter, error)
	ReadContext(context.Context) ([]byte, error)
}

type DeviceConnection struct{ device ContextDevice }

func NewDeviceConnection(device ContextDevice) (*DeviceConnection, error) {
	if device == nil {
		return nil, errors.New("EMAPI device is required")
	}
	return &DeviceConnection{device: device}, nil
}

func (c *DeviceConnection) Read(ctx context.Context) ([]byte, error) {
	return c.device.ReadContext(ctx)
}

func (c *DeviceConnection) Write(ctx context.Context, data []byte) error {
	report, err := c.device.WriteContext(ctx, data)
	if err != nil {
		return err
	}
	if report.BytesWritten != len(data) {
		return fmt.Errorf("%w: wrote %d of %d EMAPI bytes", io.ErrShortWrite, report.BytesWritten, len(data))
	}
	if !report.Success {
		return fmt.Errorf("EMAPI device write failed: %s", report.Error)
	}
	return nil
}
