package manager

import (
	"context"
	"fmt"
	"time"

	"github.com/prtmax/psdk-go/frame/device/adapter/types"
	bt "github.com/prtmax/psdk-go/frame/device/bluetooth/types"
)

// A subscription delivers notification packets; a stream Read can split or coalesce them.
type packetChannel interface {
	Watch(context.Context) <-chan []byte
	SetWriteDeadline(time.Time) error
	Write([]byte) (int, error)
	Close() error
}

type channelOpener func(context.Context, string) (packetChannel, error)

// Called with the connection locked. Open may block, so allow Release or
// Disconnect to cancel this attempt, including while a new attempt starts.
func (bc *BluetoothConnection) connectChannel() error {
	ctx, cancel := context.WithTimeout(bc.session, bc.connectTimeout)
	defer cancel()
	session, address := bc.session, bc.device.Address
	bc.mutex.Unlock()
	ch, err := bc.open(ctx, address)
	bc.mutex.Lock()
	if session.Err() != nil {
		if ch != nil {
			ch.Close()
		}
		err = session.Err()
	} else if err == nil {
		bc.channel = ch
		packets := ch.Watch(session)
		go bc.receivePackets(session, bc.readQueue, packets)
		bc.connectedState()
		return nil
	} else {
		bc.closeTransport()
		bc.setState(bt.StateDisconnected)
	}
	if bc.listener != nil {
		go bc.listener.OnConnectFail(err.Error(), err)
	}
	return err
}

func (bc *BluetoothConnection) receivePackets(session context.Context, queue chan<- []byte, packets <-chan []byte) {
	for {
		select {
		case <-session.Done():
			return
		case packet, ok := <-packets:
			if !ok {
				bc.mutex.Lock()
				if bc.session == session {
					bc.closeTransport()
					bc.setState(bt.StateDisconnected)
				}
				bc.mutex.Unlock()
				return
			}
			select {
			case queue <- packet:
			default:
			}
		}
	}
}

func writePacket(ctx context.Context, ch packetChannel, data []byte) (types.WriteReporter, error) {
	deadline, _ := ctx.Deadline()
	var count int
	err := ch.SetWriteDeadline(deadline)
	if err == nil {
		var canceled chan struct{}
		if ctx.Done() != nil {
			canceled = make(chan struct{})
			stop := context.AfterFunc(ctx, func() {
				_ = ch.SetWriteDeadline(time.Now())
				close(canceled)
			})
			defer func() {
				if !stop() {
					<-canceled
				}
			}()
		}
		count, err = ch.Write(data)
		if ctxErr := ctx.Err(); ctxErr != nil {
			err = ctxErr
		}
	}
	if err != nil {
		return types.WriteReporter{BytesWritten: count, Error: err.Error()}, err
	}
	if count != len(data) {
		err = fmt.Errorf("short BLE write: %d of %d bytes", count, len(data))
		return types.WriteReporter{BytesWritten: count, Error: err.Error()}, err
	}
	return types.WriteReporter{BytesWritten: count, Success: true}, nil
}

func (bc *BluetoothConnection) connectedState() {
	bc.setState(bt.StateConnected)
	if bc.listener != nil {
		go bc.listener.OnConnectSuccess(bc)
	}
}
