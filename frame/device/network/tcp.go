package network

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"sync/atomic"
	"time"

	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	"github.com/prtmax/psdk-go/frame/device/adapter/types"
)

type TCPOptions struct {
	LocalIP                   netip.Addr // Optional source address for a specific interface.
	ReadTimeout, WriteTimeout time.Duration
}

// TCPDevice is a raw printer connection. It serializes writes independently
// of reads, so a response reader does not block print data from being sent.
type TCPDevice struct {
	conn                      *net.TCPConn
	readGuard, writeGuard     chan struct{}
	readTimeout, writeTimeout time.Duration
	closed                    atomic.Bool
}

var _ basic.ConnectedDevice = (*TCPDevice)(nil)

func DialTCP(ctx context.Context, endpoint netip.AddrPort, opts TCPOptions) (*TCPDevice, error) {
	if !endpoint.IsValid() || endpoint.Port() == 0 || endpoint.Addr().IsUnspecified() || endpoint.Addr().IsMulticast() || opts.ReadTimeout < 0 || opts.WriteTimeout < 0 {
		return nil, errors.New("invalid TCP printer options")
	}
	network := "tcp6"
	if endpoint.Addr().Unmap().Is4() {
		endpoint = netip.AddrPortFrom(endpoint.Addr().Unmap(), endpoint.Port())
		network = "tcp4"
	}
	dial := net.Dialer{}
	if opts.LocalIP.IsValid() {
		ip := opts.LocalIP.Unmap()
		if ip.Is4() != (network == "tcp4") || ip.IsMulticast() {
			return nil, errors.New("invalid TCP printer source address")
		}
		dial.LocalAddr = net.TCPAddrFromAddrPort(netip.AddrPortFrom(ip, 0))
	}
	conn, err := dial.DialContext(ctx, network, endpoint.String())
	if err != nil {
		return nil, err
	}
	return newTCPDevice(conn.(*net.TCPConn), opts), nil
}

// AdoptTCP transfers ownership of an already connected socket to the SDK.
// On error the caller still owns conn. LocalIP applies to dialing only.
func AdoptTCP(conn *net.TCPConn, opts TCPOptions) (*TCPDevice, error) {
	if conn == nil || conn.RemoteAddr() == nil || opts.ReadTimeout < 0 || opts.WriteTimeout < 0 {
		return nil, errors.New("invalid TCP printer connection")
	}
	return newTCPDevice(conn, opts), nil
}

func newTCPDevice(conn *net.TCPConn, opts TCPOptions) *TCPDevice {
	return &TCPDevice{conn: conn, readGuard: make(chan struct{}, 1), writeGuard: make(chan struct{}, 1), readTimeout: opts.ReadTimeout, writeTimeout: opts.WriteTimeout}
}

func (d *TCPDevice) DeviceName() string { return d.conn.RemoteAddr().String() }

func (d *TCPDevice) ConnectionState() string {
	if d.closed.Load() {
		return "DISCONNECTED"
	}
	return "CONNECTED"
}

func (d *TCPDevice) Close() error {
	if d.closed.Swap(true) {
		return nil
	}
	err := d.conn.Close()
	if errors.Is(err, net.ErrClosed) {
		return nil
	}
	return err
}

// Read returns one TCP fragment. Calls which need an entire printer frame
// must feed the fragments into the protocol parser.
func (d *TCPDevice) Read() ([]byte, error) {
	return d.ReadFragment(context.Background())
}

func (d *TCPDevice) ReadFragment(ctx context.Context) ([]byte, error) {
	b := make([]byte, 4096)
	n, err := d.ReadContext(ctx, b)
	if n == 0 {
		return nil, err
	}
	return b[:n], err
}

func (d *TCPDevice) Write(data []byte) (types.WriteReporter, error) {
	n, err := d.WriteContext(context.Background(), data)
	r := types.WriteReporter{BytesWritten: n, Success: err == nil}
	if err != nil {
		r.Error = err.Error()
	}
	return r, err
}

func (d *TCPDevice) ReadContext(ctx context.Context, dst []byte) (int, error) {
	return d.withDeadline(ctx, d.readGuard, d.readTimeout, d.conn.SetReadDeadline, func() (int, error) { return d.conn.Read(dst) })
}

func (d *TCPDevice) WriteContext(ctx context.Context, src []byte) (int, error) {
	return d.withDeadline(ctx, d.writeGuard, d.writeTimeout, d.conn.SetWriteDeadline, func() (int, error) {
		n, err := d.conn.Write(src)
		if err == nil && n != len(src) {
			err = io.ErrShortWrite
		}
		return n, err
	})
}

func (d *TCPDevice) withDeadline(ctx context.Context, guard chan struct{}, timeout time.Duration, set func(time.Time) error, op func() (int, error)) (int, error) {
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case guard <- struct{}{}:
	}
	defer func() { <-guard }()
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if d.closed.Load() {
		return 0, net.ErrClosed
	}
	if ctx.Done() == nil {
		n, err := op()
		return n, d.handleTCPError(err)
	}
	deadline, _ := ctx.Deadline()
	if err := set(deadline); err != nil {
		return 0, d.handleTCPError(err)
	}
	interrupt := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		_ = set(time.Now())
		close(interrupt)
	})
	n, err := op()
	if !stop() {
		<-interrupt
	}
	_ = set(time.Time{})
	if err != nil && (ctx.Err() != nil || !deadline.IsZero() && !time.Now().Before(deadline) && isTimeout(err)) {
		if ctx.Err() != nil {
			return n, ctx.Err()
		}
		return n, context.DeadlineExceeded
	}
	return n, d.handleTCPError(err)
}

func isTimeout(err error) bool {
	var e net.Error
	return errors.As(err, &e) && e.Timeout()
}

func (d *TCPDevice) handleTCPError(err error) error {
	if err != nil && !isTimeout(err) {
		_ = d.Close()
	}
	return err
}

// Stream presents a context-bound io.ReadWriter for APIs that consume raw
// streams, including XPL's writer. Closing the returned stream closes d.
func (d *TCPDevice) Stream(ctx context.Context) io.ReadWriteCloser {
	return tcpStream{device: d, ctx: ctx}
}

type tcpStream struct {
	device *TCPDevice
	ctx    context.Context
}

func (s tcpStream) Read(p []byte) (int, error)  { return s.device.ReadContext(s.ctx, p) }
func (s tcpStream) Write(p []byte) (int, error) { return s.device.WriteContext(s.ctx, p) }
func (s tcpStream) Close() error                { return s.device.Close() }

// String returns only the peer endpoint and connection state.
func (d *TCPDevice) String() string {
	return fmt.Sprintf("printer %s (%s)", d.DeviceName(), d.ConnectionState())
}
