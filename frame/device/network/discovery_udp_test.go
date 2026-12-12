//go:build unix || windows

package network

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"testing"
	"time"
)

var udpLoopback = netip.MustParseAddr("127.0.0.1")

func listenDiscoveryLocal(t *testing.T) *net.UDPConn {
	t.Helper()
	server, err := net.ListenUDP("udp4", net.UDPAddrFromAddrPort(netip.AddrPortFrom(udpLoopback, 0)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })
	if err := server.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return server
}

func TestDiscoverUDPLoopbackAllVendors(t *testing.T) {
	for _, c := range []struct {
		protocol UDPProtocol
		probe    string
		reply    []byte
	}{
		{UDPDiagnostic, DiagnosticProbe, []byte("NET BROADCAST,MODEL:D300Kp,WIFI IP:192.168.1.77")},
		{UDPInkjet, InkjetProbe, makeInkjetReply()},
		{UDPSublimation, SublimationProbe, makeSublimationReply()},
	} {
		t.Run(fmt.Sprint(c.protocol), func(t *testing.T) {
			t.Parallel()
			server := listenDiscoveryLocal(t)
			result := make(chan error, 1)
			go func() {
				var buf [64]byte
				n, peer, err := server.ReadFromUDPAddrPort(buf[:])
				if err == nil && string(buf[:n]) != c.probe {
					err = fmt.Errorf("wrong probe: %x", buf[:n])
				}
				if err == nil {
					for _, reply := range [][]byte{make([]byte, 9000), {0}, c.reply, c.reply} {
						if _, err = server.WriteToUDPAddrPort(reply, peer); err != nil {
							break
						}
					}
				}
				result <- err
			}()
			addr := server.LocalAddr().(*net.UDPAddr).AddrPort()
			found, err := DiscoverUDP(context.Background(), UDPDiscoveryOptions{
				Protocol: c.protocol, Local: netip.AddrPortFrom(udpLoopback, 0),
				Destinations: []netip.AddrPort{addr, addr}, Timeout: 250 * time.Millisecond,
			})
			if err != nil || len(found) != 1 || found[0].Endpoint.String() != "192.168.1.77:9100" {
				t.Fatalf("found %+v, error %v", found, err)
			}
			if err := <-result; err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestDiscoverUDPStopsOnCancellation(t *testing.T) {
	server := listenDiscoveryLocal(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		var probe [64]byte
		_, _, _ = server.ReadFromUDPAddrPort(probe[:])
		cancel()
	}()
	_, err := DiscoverUDP(ctx, UDPDiscoveryOptions{
		Protocol: UDPDiagnostic, Local: netip.AddrPortFrom(udpLoopback, 0),
		Destinations: []netip.AddrPort{server.LocalAddr().(*net.UDPAddr).AddrPort()}, Timeout: 10 * time.Second,
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("discovery did not return cancellation: %v", err)
	}
}

func TestDefaultDiscoveryPorts(t *testing.T) {
	for p, port := range map[UDPProtocol]uint16{UDPDiagnostic: 22369, UDPInkjet: 65534, UDPSublimation: 1901} {
		opts, err := DefaultUDPDiscoveryOptions(p)
		if err != nil || opts.Local.Port() != port || len(opts.Destinations) != 1 || opts.Destinations[0].Port() != uint16(p) {
			t.Fatalf("%d options: %+v, error %v", p, opts, err)
		}
	}
}
