package wifi

import (
	"bytes"
	"fmt"
	"strings"
)

type LinkState uint8

const (
	LinkUnknown LinkState = iota
	LinkConnected
	LinkDisconnected
)

func parseLinkStateLine(line string) (LinkState, bool) {
	const prefix = "GETLINKSTATE:"
	line = strings.TrimSpace(line)
	if len(line) < len(prefix) || !strings.EqualFold(line[:len(prefix)], prefix) {
		return LinkUnknown, false
	}
	payload := strings.TrimSpace(line[len(prefix):])
	state, _, _ := strings.Cut(payload, ",")
	state = strings.TrimSpace(state)
	switch {
	case strings.EqualFold(state, "connected"):
		return LinkConnected, true
	case strings.EqualFold(state, "disconnected"):
		return LinkDisconnected, true
	default:
		return LinkUnknown, payload != ""
	}
}

// ParseBluetoothLinkState finds the last nonempty GETLINKSTATE reply in text.
func ParseBluetoothLinkState(text string) LinkState {
	found := LinkUnknown
	for len(text) != 0 {
		i := strings.IndexAny(text, "\r\n")
		if i < 0 {
			i = len(text)
		}
		if state, ok := parseLinkStateLine(text[:i]); ok {
			found = state
		}
		text = text[min(i+1, len(text)):]
	}
	return found
}

// LinkStateBuffer reassembles Bluetooth AT replies split across notifications.
// Its zero value bounds a single incomplete line to 4096 bytes.
type LinkStateBuffer struct {
	pending []byte
	limit   int
	discard bool
}

func NewLinkStateBuffer(limit int) (*LinkStateBuffer, error) {
	if limit < 1 {
		return nil, fmt.Errorf("link-state buffer limit must be positive")
	}
	return &LinkStateBuffer{limit: limit}, nil
}

func (b *LinkStateBuffer) Reset() { b.pending, b.discard = b.pending[:0], false }

// Add returns the latest complete matching line in p. A line over the bound
// is discarded until its delimiter instead of treating its suffix as a reply.
func (b *LinkStateBuffer) Add(p []byte) (found LinkState, matched bool, err error) {
	limit := b.limit
	if limit == 0 {
		limit = 4096
	}
	for len(p) != 0 {
		i := bytes.IndexAny(p, "\r\n")
		complete := i >= 0
		if !complete {
			i = len(p)
		}
		if !b.discard && i > limit-len(b.pending) {
			b.pending = b.pending[:0]
			b.discard = true
			err = fmt.Errorf("Bluetooth AT link-state line exceeded %d bytes", limit)
		}
		if !b.discard {
			if len(b.pending) == 0 && complete {
				if state, ok := parseLinkStateLine(string(p[:i])); ok {
					found, matched = state, true
				}
			} else {
				b.pending = append(b.pending, p[:i]...)
				if complete {
					if state, ok := parseLinkStateLine(string(b.pending)); ok {
						found, matched = state, true
					}
				}
			}
		}
		if complete {
			b.Reset()
		}
		p = p[min(i+1, len(p)):]
	}
	return found, matched, err
}
