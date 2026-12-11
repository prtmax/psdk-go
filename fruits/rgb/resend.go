package rgb

import (
	"context"
	"errors"
	"sync"
	"time"
)

var (
	ErrResendRequested = errors.New("RGB printer requested a packet resend")
	ErrTransferBusy    = errors.New("RGB transfer write already in progress")
)

// TransferSession coordinates one BITMAP_SN image with the application's
// existing notification reader. It does not start an additional reader or timer.
// After ErrResendRequested, call ResendPending once the device is ready.
type TransferSession struct {
	image  *ImageTransfer
	writer Writer
	delay  time.Duration
	mu     sync.Mutex
	active context.CancelCauseFunc
	packet int
	queued bool
}

func NewTransferSession(img *ImageTransfer, writer Writer, delay time.Duration) (*TransferSession, error) {
	if img == nil || writer == nil || delay < 0 {
		return nil, errors.New("invalid RGB transfer session settings")
	}
	return &TransferSession{image: img, writer: writer, delay: delay}, nil
}

// NotifyResponse accepts one device notification. A valid request replaces
// older requests and cancels in-flight writes so they cannot race a resend.
func (s *TransferSession) NotifyResponse(message string) (bool, error) {
	packet, ok, err := ParseResendRequest(message)
	if err != nil || !ok || packet >= s.image.PacketCount() {
		return false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packet, s.queued = packet, true
	if s.active != nil {
		s.active(ErrResendRequested)
	}
	return true, nil
}

func (s *TransferSession) Send(ctx context.Context) error {
	_, err := s.run(ctx, false)
	return err
}

// ResendPending claims the current request and sends packets from its index.
// A newer request that arrives during the resend remains queued.
func (s *TransferSession) ResendPending(ctx context.Context) (bool, error) {
	return s.run(ctx, true)
}

func (s *TransferSession) run(ctx context.Context, resend bool) (bool, error) {
	s.mu.Lock()
	if s.active != nil {
		s.mu.Unlock()
		return false, ErrTransferBusy
	}
	if err := ctx.Err(); err != nil {
		s.mu.Unlock()
		return false, err
	}
	if resend && !s.queued {
		s.mu.Unlock()
		return false, nil
	}
	packet := s.packet
	s.queued = false
	work, cancel := context.WithCancelCause(ctx)
	s.active = cancel
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.active = nil
		cancel(nil)
		s.mu.Unlock()
	}()
	var err error
	if resend {
		err = s.image.Resend(work, s.writer, packet, s.delay)
	} else {
		err = s.image.Send(work, s.writer, s.delay)
	}
	if errors.Is(context.Cause(work), ErrResendRequested) {
		return true, ErrResendRequested
	}
	return true, err
}
