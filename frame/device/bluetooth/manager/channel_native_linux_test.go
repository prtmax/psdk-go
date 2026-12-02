//go:build allblue && cgo && linux

package manager

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"testing"
	"time"

	allblue "github.com/fewensa/allblue/go"
	"github.com/fewensa/allblue/go/serial"
	bt "github.com/prtmax/psdk-go/frame/device/bluetooth/types"
	"golang.org/x/sys/unix"
)

// A pseudo-terminal drives the real ALLBlue channel and callbacks, with no BLE hardware.
func TestNativeChannelRoundTrip(t *testing.T) {
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY|unix.O_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer master.Close()
	fd := int(master.Fd())
	if err := unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0); err != nil {
		t.Fatal(err)
	}
	n, err := unix.IoctlGetInt(fd, unix.TIOCGPTN)
	if err != nil {
		t.Fatal(err)
	}
	conn := NewBluetoothConnection(nil, &bt.BluetoothDevice{Address: "native-test"}, nil)
	conn.open = func(ctx context.Context, _ string) (packetChannel, error) {
		ch, err := allblue.Open(ctx, serial.Endpoint{Path: fmt.Sprintf("/dev/pts/%d", n), BaudRate: 115200})
		if err != nil {
			return nil, err
		}
		return ch, nil
	}
	if err := conn.Connect(""); err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	frame := []byte{0, 255, 1, 13, 10}
	report, err := conn.Write(frame)
	if err != nil || !report.Success || report.BytesWritten != len(frame) {
		t.Fatal(report, err)
	}
	if err := master.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, len(frame))
	if _, err := io.ReadFull(master, got); err != nil || !bytes.Equal(got, frame) {
		t.Fatal(got, err)
	}
	conn.SetReadTimeout(time.Second)
	if _, err := master.Write(frame); err != nil {
		t.Fatal(err)
	}
	got = nil
	for len(got) < len(frame) {
		p, err := conn.Read()
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, p...)
	}
	if !bytes.Equal(frame, got) {
		t.Fatal(got)
	}
}
