package network

import (
	"context"
	"errors"
	"io"
	"net"
	"net/netip"
	"testing"
	"time"
)

func tcpPair(t *testing.T, opts TCPOptions) (*TCPDevice, *net.TCPConn) {
	t.Helper()
	l, err := net.ListenTCP("tcp4", net.TCPAddrFromAddrPort(netip.MustParseAddrPort("127.0.0.1:0")))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	_ = l.SetDeadline(time.Now().Add(2 * time.Second))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	d, err := DialTCP(ctx, l.Addr().(*net.TCPAddr).AddrPort(), opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	p, err := l.AcceptTCP()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.Close() })
	_ = p.SetDeadline(time.Now().Add(2 * time.Second))
	return d, p
}

func TestTCPDeviceStreamsBytes(t *testing.T) {
	d, peer := tcpPair(t, TCPOptions{LocalIP: netip.MustParseAddr("127.0.0.1"), ReadTimeout: time.Second})
	if d.ConnectionState() != "CONNECTED" || d.DeviceName() != peer.LocalAddr().String() {
		t.Fatal(d)
	}
	request := []byte{0x1b, 0x40, 0x1b, 0x69, 0, 0xff}
	r, err := d.Write(request)
	if err != nil || !r.Success || r.BytesWritten != len(request) {
		t.Fatalf("write: %+v, %v", r, err)
	}
	received := make([]byte, len(request))
	if _, err := io.ReadFull(peer, received); err != nil || string(received) != string(request) {
		t.Fatalf("peer read: %x, %v", received, err)
	}
	if _, err := peer.Write([]byte("OK")); err != nil {
		t.Fatal(err)
	}
	var reply [2]byte
	if _, err := io.ReadFull(d.Stream(context.Background()), reply[:]); err != nil || string(reply[:]) != "OK" {
		t.Fatalf("stream read: %q, %v", reply, err)
	}
	if err := peer.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Read(); !errors.Is(err, io.EOF) || d.ConnectionState() != "DISCONNECTED" {
		t.Fatalf("peer disconnect: %v, %s", err, d.ConnectionState())
	}
}

func TestTCPDeviceDeadlineAndCancellationDoNotPoisonNextRead(t *testing.T) {
	d, peer := tcpPair(t, TCPOptions{})
	short, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if _, err := d.ReadFragment(short); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline, got %v", err)
	}
	ctx, cancelRead := context.WithCancel(context.Background())
	defer cancelRead()
	release := make(chan error, 1)
	go func() {
		_, err := d.ReadFragment(ctx)
		release <- err
	}()
	// A separate write must complete with the reader still waiting.
	if r, err := d.Write([]byte("x")); err != nil || !r.Success {
		t.Fatalf("write during read: %+v, %v", r, err)
	}
	cancelRead()
	select {
	case err := <-release:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancellation did not interrupt read")
	}
	if _, err := peer.Write([]byte{0x06}); err != nil {
		t.Fatal(err)
	}
	long, done := context.WithTimeout(context.Background(), time.Second)
	defer done()
	if data, err := d.ReadFragment(long); err != nil || string(data) != "\x06" {
		t.Fatalf("read after cancellation: %x, %v", data, err)
	}
}
