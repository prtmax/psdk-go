//go:build unix || windows

package network

import (
	"net"
	"net/netip"
	"syscall"
)

func configureUDP(conn *net.UDPConn, local netip.Addr, groups []netip.Addr) error {
	raw, err := conn.SyscallConn()
	if err != nil {
		return err
	}
	var sockErr error
	if err := raw.Control(func(fd uintptr) {
		s := socketHandle(fd)
		sockErr = syscall.SetsockoptInt(s, syscall.SOL_SOCKET, syscall.SO_BROADCAST, 1)
		if sockErr != nil || len(groups) == 0 {
			return
		}
		iface := local.As4()
		if !local.IsUnspecified() {
			sockErr = syscall.SetsockoptInet4Addr(s, syscall.IPPROTO_IP, syscall.IP_MULTICAST_IF, iface)
			if sockErr != nil {
				return
			}
		}
		for _, group := range groups {
			m := syscall.IPMreq{Multiaddr: group.As4(), Interface: iface}
			sockErr = syscall.SetsockoptIPMreq(s, syscall.IPPROTO_IP, syscall.IP_ADD_MEMBERSHIP, &m)
			if sockErr != nil {
				return
			}
		}
	}); err != nil {
		return err
	}
	return sockErr
}
