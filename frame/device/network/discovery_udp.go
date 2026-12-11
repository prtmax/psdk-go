package network

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"time"
)

type UDPDiscoveryOptions struct {
	Protocol UDPProtocol
	// Local may include a concrete interface address. Port zero lets the OS
	// allocate a port; use DefaultUDPDiscoveryOptions for legacy bind ports.
	Local        netip.AddrPort
	Destinations []netip.AddrPort
	Timeout      time.Duration
	Interval     time.Duration // Zero sends one probe to each destination.
	Decode       DecodeOptions
}

// DefaultUDPDiscoveryOptions chooses the vendor's local bind port and LAN
// broadcast/multicast target. Callers can substitute an interface broadcast
// or explicit target on hosts with multiple network adapters.
func DefaultUDPDiscoveryOptions(protocol UDPProtocol) (UDPDiscoveryOptions, error) {
	probe, bindPort := protocol.probe()
	if probe == "" {
		return UDPDiscoveryOptions{}, fmt.Errorf("unsupported printer discovery protocol %d", protocol)
	}
	dest := netip.AddrFrom4([4]byte{255, 255, 255, 255})
	if protocol == UDPInkjet {
		dest = netip.MustParseAddr(InkjetMulticastGroup)
	}
	return UDPDiscoveryOptions{
		Protocol: protocol, Local: netip.AddrPortFrom(netip.IPv4Unspecified(), bindPort),
		Destinations: []netip.AddrPort{netip.AddrPortFrom(dest, uint16(protocol))},
		Timeout:      time.Second, Interval: 250 * time.Millisecond,
	}, nil
}

// DiscoverUDP sends a short, caller-scoped batch of printer discovery probes.
// It returns each reply endpoint once, in arrival order. Expiry of the scan
// window is normal; cancellation or socket errors return partial results.
func DiscoverUDP(ctx context.Context, opts UDPDiscoveryOptions) ([]Printer, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	wire, _ := opts.Protocol.probe()
	if wire == "" || opts.Timeout <= 0 || opts.Interval < 0 || len(opts.Destinations) == 0 || !opts.Local.Addr().Is4() || opts.Local.Addr().IsMulticast() {
		return nil, errors.New("invalid UDP printer discovery options")
	}
	var groups []netip.Addr
	dests := make([]netip.AddrPort, 0, len(opts.Destinations))
	seenDest := make(map[netip.AddrPort]struct{}, len(opts.Destinations))
	seenGroup := make(map[netip.Addr]struct{})
	for _, addr := range opts.Destinations {
		if !addr.Addr().Is4() || addr.Addr().IsUnspecified() || addr.Port() == 0 {
			return nil, errors.New("discovery needs an IPv4 destination and nonzero port")
		}
		if _, seen := seenDest[addr]; !seen {
			seenDest[addr] = struct{}{}
			dests = append(dests, addr)
		}
		if addr.Addr().IsMulticast() {
			if _, seen := seenGroup[addr.Addr()]; !seen {
				seenGroup[addr.Addr()] = struct{}{}
				groups = append(groups, addr.Addr())
			}
		}
	}
	bind := opts.Local
	if len(groups) > 0 {
		// The local wildcard accepts both multicast datagrams and unicast replies;
		// group membership and outgoing multicast still use the chosen interface.
		bind = netip.AddrPortFrom(netip.IPv4Unspecified(), bind.Port())
	}
	conn, err := net.ListenUDP("udp4", net.UDPAddrFromAddrPort(bind))
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	if err := configureUDP(conn, opts.Local.Addr(), groups); err != nil {
		return nil, fmt.Errorf("configure discovery socket: %w", err)
	}
	deadline := time.Now().Add(opts.Timeout)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	if err := conn.SetWriteDeadline(deadline); err != nil {
		return nil, err
	}
	payload := []byte(wire)
	send := func() error {
		var errs error
		sent := false
		for _, dest := range dests {
			if _, err := conn.WriteToUDPAddrPort(payload, dest); err != nil {
				errs = errors.Join(errs, err)
			} else {
				sent = true
			}
		}
		if sent {
			return nil
		}
		return errs
	}
	var found []Printer
	seen := make(map[netip.AddrPort]struct{})
	buffer := make([]byte, maxDiagnosticBytes+1)
	nextProbe := time.Now()
	for time.Now().Before(deadline) {
		if err := ctx.Err(); err != nil {
			return found, err
		}
		if !time.Now().Before(nextProbe) {
			if err := send(); err != nil {
				if ctxErr := ctx.Err(); ctxErr != nil {
					return found, ctxErr
				}
				return found, fmt.Errorf("send printer discovery probe: %w", err)
			}
			nextProbe = deadline
			if opts.Interval > 0 {
				nextProbe = time.Now().Add(opts.Interval)
			}
		}
		readUntil := deadline
		if nextProbe.Before(readUntil) {
			readUntil = nextProbe
		}
		if err := conn.SetReadDeadline(readUntil); err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return found, ctxErr
			}
			return found, err
		}
		for time.Now().Before(readUntil) {
			n, source, err := conn.ReadFromUDPAddrPort(buffer)
			if err != nil {
				if ctxErr := ctx.Err(); ctxErr != nil {
					return found, ctxErr
				}
				var e net.Error
				if errors.As(err, &e) && e.Timeout() {
					break
				}
				if isOversizedUDP(err) {
					continue
				}
				return found, err
			}
			if n >= len(buffer) {
				continue
			}
			p, ok := opts.Protocol.DecodeReply(buffer[:n], source.Addr(), opts.Decode)
			if _, exists := seen[p.Endpoint]; ok && !exists {
				seen[p.Endpoint] = struct{}{}
				found = append(found, p)
			}
		}
	}
	if ctxDeadline, ok := ctx.Deadline(); ok && !time.Now().Before(ctxDeadline) {
		return found, context.DeadlineExceeded
	}
	return found, ctx.Err()
}
