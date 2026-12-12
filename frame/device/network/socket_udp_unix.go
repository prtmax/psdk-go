//go:build unix

package network

type socketHandle = int

// On Unix truncated UDP datagrams return the bytes that fit without an error.
func isOversizedUDP(error) bool { return false }
