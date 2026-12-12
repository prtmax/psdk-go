package sublimation

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"
)

const MaxBulkChunkSize = 16384

// Transport writes all bytes or returns an error. The final flag is available
// to transports that signal completion out of band. Read returns one fragment.
type Transport interface {
	Write(ctx context.Context, data []byte, final bool) error
	Read(ctx context.Context) ([]byte, error)
}

type ExchangeOptions struct {
	Timeout       time.Duration // Zero uses the client timeout (45s for a bulk exchange).
	SerialFraming Framing       // Adaptive, SerialLegacy, or SerialExtended.
	Match         func(request, response []byte) bool
}

type Client struct {
	transport     Transport
	timeout       time.Duration
	gate          chan struct{}
	buffer        []byte
	onUnsolicited func([]byte)
}

// NewClient serializes requests and bulk jobs over one connection. Callbacks
// run on that connection's request path; they must not reenter the client.
func NewClient(t Transport, timeout time.Duration, onUnsolicited func([]byte)) (*Client, error) {
	if t == nil || timeout < 0 {
		return nil, errors.New("invalid sublimation client configuration")
	}
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	return &Client{transport: t, timeout: timeout, gate: make(chan struct{}, 1), onUnsolicited: onUnsolicited}, nil
}

func (c *Client) acquire(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case c.gate <- struct{}{}:
		if err := ctx.Err(); err != nil {
			c.release()
			return err
		}
		return nil
	}
}

func (c *Client) release() { <-c.gate }

func (c *Client) WriteOnly(ctx context.Context, request []byte, final bool) error {
	if len(request) == 0 {
		return errors.New("empty sublimation request")
	}
	if err := c.acquire(ctx); err != nil {
		return err
	}
	defer c.release()
	return c.transport.Write(ctx, request, final)
}

func (c *Client) Exchange(ctx context.Context, request []byte, opts ExchangeOptions) ([]byte, error) {
	return c.exchange(ctx, request, len(request), opts, nil)
}

// ExchangeBulk writes chunks without interleaving other commands, then waits
// for a matching response. A failed exchange is never replayed automatically.
func (c *Client) ExchangeBulk(ctx context.Context, payload []byte, chunkSize int, opts ExchangeOptions, onProgress func(sent, total int)) ([]byte, error) {
	if chunkSize < 1 || chunkSize > MaxBulkChunkSize {
		return nil, errors.New("invalid sublimation bulk chunk size")
	}
	if opts.Timeout == 0 {
		opts.Timeout = 45 * time.Second
	}
	return c.exchange(ctx, payload, chunkSize, opts, onProgress)
}

func (c *Client) exchange(ctx context.Context, request []byte, chunkSize int, opts ExchangeOptions, onProgress func(int, int)) ([]byte, error) {
	if err := c.acquire(ctx); err != nil {
		return nil, err
	}
	defer c.release()
	return c.exchangeLocked(ctx, request, chunkSize, opts, onProgress)
}

func (c *Client) exchangeLocked(ctx context.Context, request []byte, chunkSize int, opts ExchangeOptions, onProgress func(int, int)) (result []byte, err error) {
	if len(request) < 4 || chunkSize < 1 || opts.Timeout < 0 || (opts.SerialFraming != Adaptive && opts.SerialFraming != SerialLegacy && opts.SerialFraming != SerialExtended) {
		return nil, errors.New("invalid sublimation exchange")
	}
	defer func() {
		if err != nil {
			c.buffer = nil
		}
	}()
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = c.timeout
	}
	wait, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if opts.Match == nil {
		opts.Match = MatchResponse
	}
	// Frames already read before the request cannot be replies to this write.
	for {
		pending, err := c.nextFrame(opts.SerialFraming)
		if err != nil {
			return nil, err
		}
		if pending == nil {
			break
		}
		c.notify(pending)
	}
	for i := 0; i < len(request); {
		n := min(chunkSize, len(request)-i)
		if err := wait.Err(); err != nil {
			return nil, err
		}
		if err := c.transport.Write(wait, request[i:i+n], i+n == len(request)); err != nil {
			return nil, fmt.Errorf("write sublimation command at byte %d: %w", i, err)
		}
		i += n
		if onProgress != nil && i < len(request) {
			onProgress(i, len(request))
		}
	}
	for {
		if err := wait.Err(); err != nil {
			return nil, err
		}
		response, err := c.nextFrame(opts.SerialFraming)
		if err != nil {
			return nil, err
		}
		if response != nil {
			if opts.Match(request, response) {
				if onProgress != nil {
					onProgress(len(request), len(request))
				}
				return slices.Clone(response), nil
			}
			c.notify(response)
			continue
		}
		fragment, err := c.transport.Read(wait)
		if err != nil {
			return nil, err
		}
		if len(fragment) == 0 {
			return nil, io.ErrNoProgress
		}
		if len(fragment) > 2*(MaxRPCResponsePayload+RPCHeaderSize)-len(c.buffer) {
			return nil, errors.New("sublimation receive buffer limit exceeded")
		}
		c.buffer = append(c.buffer, fragment...)
	}
}

func (c *Client) nextFrame(serialFraming Framing) ([]byte, error) {
	mode := Adaptive
	if serialFraming != Adaptive && bytes.HasPrefix(c.buffer, []byte("\x1f\x52\x09")) {
		mode = serialFraming
	}
	n, err := FrameLength(c.buffer, mode)
	if n == 0 || err != nil {
		return nil, err
	}
	out := c.buffer[:n:n]
	c.buffer = c.buffer[n:]
	if len(c.buffer) == 0 {
		c.buffer = nil
	}
	return out, nil
}

func (c *Client) notify(p []byte) {
	if c.onUnsolicited != nil {
		c.onUnsolicited(slices.Clone(p))
	}
}
