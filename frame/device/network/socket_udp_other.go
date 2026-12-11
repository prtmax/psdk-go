//go:build !unix && !windows

package network

import (
	"errors"
	"net"
	"net/netip"
)

func configureUDP(*net.UDPConn, netip.Addr, []netip.Addr) error {
	return errors.New("UDP discovery socket options are not supported on this OS")
}

func isOversizedUDP(error) bool { return false }
