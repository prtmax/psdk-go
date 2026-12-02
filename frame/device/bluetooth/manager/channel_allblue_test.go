//go:build allblue && cgo && (linux || windows || darwin)

package manager

import (
	"context"
	"errors"
	"testing"

	"github.com/prtmax/psdk-go/frame/device/bluetooth/interfaces"
	bt "github.com/prtmax/psdk-go/frame/device/bluetooth/types"
)

func TestManagerSelectsNativeTransport(t *testing.T) {
	bm := &BluetoothManagerImpl{initialized: true, connections: make(map[string]interfaces.Connection)}
	device := &bt.BluetoothDevice{}
	c, err := bm.CreateConnection(device, nil)
	if err != nil {
		t.Fatal(err)
	}
	conn := c.(*BluetoothConnection)
	if conn.open == nil {
		t.Fatal("manager did not select native transport")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := conn.open(ctx, device.Address); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if direct := NewBluetoothConnection(bm.GetAdapter(), device, nil); direct.open != nil {
		t.Fatal("direct adapter overridden")
	}
}
