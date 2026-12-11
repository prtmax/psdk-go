package network

import (
	"errors"
	"syscall"

	"golang.org/x/sys/windows"
)

type socketHandle = syscall.Handle

func isOversizedUDP(err error) bool { return errors.Is(err, windows.WSAEMSGSIZE) }
