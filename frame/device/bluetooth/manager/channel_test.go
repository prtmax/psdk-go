package manager

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	bt "github.com/prtmax/psdk-go/frame/device/bluetooth/types"
)

func TestSimulatedConnection(t *testing.T) {
	bm := GetLegacyInstance()
	if err := bm.Initialize(); err != nil {
		t.Fatal(err)
	}
	device := &bt.BluetoothDevice{Address: "test-sim", Name: "Sim"}
	conn, err := bm.CreateConnection(device, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := conn.(*BLEConnection); !ok {
		t.Fatalf("legacy connection: %T", conn)
	}
	defer conn.Release()
	for attempt := 0; attempt < 2; attempt++ {
		if err := conn.Connect(""); err != nil {
			t.Fatal(err)
		}
		report, err := conn.Write([]byte{0, 255})
		if err != nil || !report.Success || report.BytesWritten != 2 {
			t.Fatal(report, err)
		}
		data, err := conn.Read()
		if err != nil || string(data) != "simulated response" {
			t.Fatalf("read %q, %v", data, err)
		}
		if err := conn.Disconnect(); err != nil {
			t.Fatal(err)
		}
	}
	if err := conn.Release(); err != nil {
		t.Fatal(err)
	}
	if bm.GetConnection(device.Address) != nil {
		t.Fatal("released legacy connection retained")
	}
}

type testChannel struct {
	packets  chan []byte
	deadline time.Time
	closed   chan struct{}
	written  []byte
}

func (c *testChannel) Watch(context.Context) <-chan []byte { return c.packets }
func (c *testChannel) Write(p []byte) (int, error) {
	c.written = append([]byte(nil), p...)
	return len(p), nil
}
func (c *testChannel) SetWriteDeadline(d time.Time) error { c.deadline = d; return nil }
func (c *testChannel) Close() error                       { close(c.closed); return nil }

func TestChannelConnection(t *testing.T) {
	c := &testChannel{packets: make(chan []byte, 2), closed: make(chan struct{})}
	device := &bt.BluetoothDevice{Address: "printer"}
	conn := NewBluetoothConnection(nil, device, nil)
	conn.open = func(ctx context.Context, address string) (packetChannel, error) {
		if _, ok := ctx.Deadline(); !ok || address != device.Address {
			t.Errorf("open deadline=%t address=%s", ok, address)
		}
		return c, nil
	}
	if err := conn.Connect(bt.ServiceUUID); err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	payload := bytes.Repeat([]byte{255, 0}, 33)
	report, err := conn.Write(payload)
	if err != nil || !report.Success || report.BytesWritten != len(payload) || !bytes.Equal(c.written, payload) || c.deadline.IsZero() {
		t.Fatal(report, err)
	}
	c.packets <- []byte("ab")
	c.packets <- []byte("c")
	for _, want := range []string{"ab", "c"} {
		p, err := conn.Read()
		if err != nil || string(p) != want {
			t.Fatal(p, err)
		}
	}
	conn.SetReadTimeout(time.Millisecond)
	if _, err := conn.Read(); err == nil || err.Error() != "read timeout" {
		t.Fatal(err)
	}
	conn.SetReadTimeout(time.Minute)
	result := make(chan error, 1)
	go func() { _, err := conn.Read(); result <- err }()
	if err := conn.Release(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if err == nil {
			t.Fatal("released read succeeded")
		}
	case <-time.After(time.Second):
		t.Fatal("release did not wake reader")
	}
	select {
	case <-c.closed:
	default:
		t.Fatal("native channel remains open")
	}
}

func TestReleaseDuringOpen(t *testing.T) {
	conn := NewBluetoothConnection(nil, &bt.BluetoothDevice{}, nil)
	started := make(chan struct{})
	conn.open = func(ctx context.Context, _ string) (packetChannel, error) {
		close(started)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	result := make(chan error, 1)
	go func() { result <- conn.Connect("") }()
	<-started
	if err := conn.Release(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("release did not cancel open")
	}
	if conn.GetState() != bt.StateReleased {
		t.Fatal(conn.GetState())
	}
}

func TestOpenTimeout(t *testing.T) {
	conn := NewBluetoothConnection(nil, &bt.BluetoothDevice{}, nil)
	conn.SetConnectTimeout(time.Millisecond)
	conn.open = func(ctx context.Context, _ string) (packetChannel, error) { <-ctx.Done(); return nil, ctx.Err() }
	if err := conn.Connect(""); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if conn.GetState() != bt.StateDisconnected {
		t.Fatal(conn.GetState())
	}
}
