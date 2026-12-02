//go:build allblue && cgo && (linux || windows || darwin)

package manager

import (
	"context"

	allblue "github.com/fewensa/allblue/go"
	"github.com/fewensa/allblue/go/ble"
)

func managerChannel(ctx context.Context, address string) (packetChannel, error) {
	ch, err := allblue.Open(ctx, ble.Endpoint{DeviceID: address, Profile: ble.ProfileIvtFF00})
	if err != nil {
		return nil, err
	}
	return ch, nil
}
