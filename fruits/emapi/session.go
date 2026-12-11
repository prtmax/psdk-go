package emapi

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"
)

// Connection represents a fragment-oriented device transport. A successful
// Write sends every byte; Read returns the next nonempty fragment. Both honor
// ctx cancellation, and Write does not retain the supplied slice.
type Connection interface {
	Write(context.Context, []byte) error
	Read(context.Context) ([]byte, error)
}

type ResponseMatcher func(Command) bool

type SessionOptions struct {
	Timeout         time.Duration // Per flow-control wait and per request attempt. Zero means 2s.
	MaxRetries      int
	LegacyReportACK bool // Echo unsolicited reports for older firmware only.
	ReportLimit     int  // Keep this many unread reports; zero means 128.
}

// DefaultSessionOptions matches the reference client timeout and query retries.
func DefaultSessionOptions() SessionOptions {
	return SessionOptions{Timeout: 2 * time.Second, MaxRetries: 3, ReportLimit: 128}
}

// Session serializes requests; printing can hold the session across chunks.
type Session struct {
	conn     Connection
	opts     SessionOptions
	gate     chan struct{}
	parser   FrameParser
	pending  []Command
	parseErr error
	frame    []byte
	flowBusy bool
	printing bool
	fault    *PrinterFaultError

	reportMu    sync.Mutex
	reports     []Report
	reportHead  int
	reportCount int
	reportLost  uint64
}

func NewSession(conn Connection, opts SessionOptions) (*Session, error) {
	if conn == nil || opts.Timeout < 0 || opts.MaxRetries < 0 || opts.MaxRetries == math.MaxInt || opts.ReportLimit < 0 {
		return nil, errors.New("invalid EMAPI session settings")
	}
	if opts.Timeout == 0 {
		opts.Timeout = 2 * time.Second
	}
	if opts.ReportLimit == 0 {
		opts.ReportLimit = 128
	}
	return &Session{conn: conn, opts: opts, gate: make(chan struct{}, 1)}, nil
}

var ErrResponseTimeout = errors.New("EMAPI response timed out")

type RemoteError struct{ Response Command }

func (e *RemoteError) Error() string {
	c := e.Response
	return fmt.Sprintf("EMAPI device returned error: type=%#02x parent=%#02x child=%#02x", c.Type, c.Parent, c.Child)
}

func (s *Session) acquire(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case s.gate <- struct{}{}:
		if err := ctx.Err(); err != nil {
			s.release()
			return err
		}
		return nil
	}
}

func (s *Session) release() { <-s.gate }

func (s *Session) SendAndWait(ctx context.Context, cmd Command, match ResponseMatcher) (Command, error) {
	if match == nil {
		return Command{}, errors.New("EMAPI response matcher is required")
	}
	if err := s.acquire(ctx); err != nil {
		return Command{}, err
	}
	defer s.release()
	return s.send(ctx, cmd, match, s.opts.MaxRetries)
}

func (s *Session) send(ctx context.Context, cmd Command, match ResponseMatcher, retries int) (Command, error) {
	var err error
	// Keep the request bytes in a reusable buffer across retries and chunks.
	s.frame, err = AppendFrame(s.frame[:0], cmd)
	if err != nil {
		return Command{}, err
	}
	for attempt := 0; attempt <= retries; attempt++ {
		if err := s.beforeSend(ctx); err != nil {
			return Command{}, err
		}
		var response Command
		var written bool
		response, written, err = s.attempt(ctx, s.frame, cmd, match)
		if err == nil {
			return response, nil
		}
		if ctx.Err() != nil {
			return Command{}, ctx.Err()
		}
		var remote *RemoteError
		if !written || (!errors.Is(err, ErrResponseTimeout) && !errors.As(err, &remote)) {
			return Command{}, err
		}
		if errors.Is(err, ErrResponseTimeout) {
			s.parser.Reset()
		}
	}
	return Command{}, fmt.Errorf("no matching EMAPI response after %d attempt(s): %w", retries+1, err)
}

func (s *Session) drainBeforeSend(ctx context.Context) error {
	for len(s.pending) > 0 {
		cmd := s.popCommand()
		if cmd.IsReport() {
			if err := s.handleReport(ctx, cmd); err != nil {
				return err
			}
		}
		// This frame was read before the request, so it cannot be its response.
	}
	if err := s.takeParseError(); err != nil {
		return err
	}
	if s.fault != nil {
		return s.fault
	}
	return ctx.Err()
}

func (s *Session) beforeSend(ctx context.Context) error {
	if err := s.drainBeforeSend(ctx); err != nil {
		return err
	}
	if !s.flowBusy {
		return ctx.Err()
	}
	wait, cancel := context.WithTimeout(ctx, s.opts.Timeout)
	defer cancel()
	for s.flowBusy {
		cmd, err := s.readCommand(wait)
		if err != nil {
			return err
		}
		if cmd.IsReport() {
			if err := s.handleReport(wait, cmd); err != nil {
				return err
			}
			if s.fault != nil {
				return s.fault
			}
		}
		if err := s.drainBeforeSend(wait); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) attempt(ctx context.Context, frame []byte, cmd Command, match ResponseMatcher) (Command, bool, error) {
	wait, cancel := context.WithTimeout(ctx, s.opts.Timeout)
	defer cancel()
	if err := s.conn.Write(wait, frame); err != nil {
		return Command{}, false, fmt.Errorf("write EMAPI request: %w", err)
	}
	for {
		response, err := s.readCommand(wait)
		if err != nil {
			return Command{}, true, err
		}
		if response.IsReport() {
			if err := s.handleReport(wait, response); err != nil {
				return Command{}, true, err
			}
			if s.fault != nil {
				return Command{}, true, s.fault
			}
			continue
		}
		wantErrorType := byte(TypeError)
		if cmd.Type == TypePassthroughRequest {
			wantErrorType = TypePassthroughError
		}
		if response.IsResponseFor(wantErrorType, cmd.Parent, cmd.Child) {
			return Command{}, true, &RemoteError{Response: response}
		}
		if match(response) {
			for len(s.pending) > 0 && s.pending[0].IsReport() {
				if err := s.handleReport(wait, s.popCommand()); err != nil {
					return Command{}, true, err
				}
			}
			if s.fault != nil {
				return Command{}, true, s.fault
			}
			return response, true, nil
		}
	}
}

func (s *Session) readCommand(ctx context.Context) (Command, error) {
	for {
		if err := ctx.Err(); err != nil {
			return Command{}, readError(err)
		}
		if len(s.pending) > 0 {
			return s.popCommand(), nil
		}
		if err := s.takeParseError(); err != nil {
			return Command{}, err
		}
		fragment, err := s.conn.Read(ctx)
		if err != nil {
			return Command{}, readError(err)
		}
		if len(fragment) == 0 {
			return Command{}, ErrResponseTimeout
		}
		s.pending, s.parseErr = s.parser.Add(fragment)
	}
}

func readError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrResponseTimeout, err)
	}
	return err
}

func (s *Session) takeParseError() error {
	err := s.parseErr
	s.parseErr = nil
	return err
}

func (s *Session) popCommand() Command {
	cmd := s.pending[0]
	s.pending[0] = Command{}
	s.pending = s.pending[1:]
	return cmd
}

func (s *Session) handleReport(ctx context.Context, cmd Command) error {
	r, err := DecodeReport(cmd)
	if err != nil {
		return err
	}
	switch status := r.Details.(type) {
	case FlowControlReport:
		s.flowBusy = status.State == FlowBusy
	case PrinterStatusReport:
		if s.printing && s.fault == nil && status.HasBlockingFault() {
			s.fault = &PrinterFaultError{Status: status}
		}
	}
	s.enqueue(r)
	if !s.opts.LegacyReportACK {
		return nil
	}
	typ := byte(TypeResponse)
	if cmd.Type == TypePassthroughRequest {
		typ = TypePassthroughResponse
	}
	var ack [MinFrameLength]byte
	frame, err := AppendFrame(ack[:0], Command{Type: typ, Parent: cmd.Parent, Child: cmd.Child})
	if err != nil {
		return err
	}
	return s.conn.Write(ctx, frame)
}

func (s *Session) enqueue(r Report) {
	s.reportMu.Lock()
	defer s.reportMu.Unlock()
	if len(s.reports) == 0 {
		s.reports = make([]Report, s.opts.ReportLimit)
	}
	i := (s.reportHead + s.reportCount) % len(s.reports)
	s.reports[i] = r
	if s.reportCount == len(s.reports) {
		s.reportHead = (s.reportHead + 1) % len(s.reports)
		s.reportLost++
		return
	}
	s.reportCount++
}

// PollReport returns the oldest queued report without reading the transport.
func (s *Session) PollReport() (Report, bool) {
	s.reportMu.Lock()
	defer s.reportMu.Unlock()
	if s.reportCount == 0 {
		return Report{}, false
	}
	r := s.reports[s.reportHead]
	s.reports[s.reportHead] = Report{}
	s.reportHead = (s.reportHead + 1) % len(s.reports)
	s.reportCount--
	return r, true
}

func (s *Session) DroppedReports() uint64 {
	s.reportMu.Lock()
	defer s.reportMu.Unlock()
	return s.reportLost
}

// ReadReport drains a queued report or waits for one from an idle connection.
func (s *Session) ReadReport(ctx context.Context) (Report, error) {
	if r, ok := s.PollReport(); ok {
		return r, nil
	}
	if err := s.acquire(ctx); err != nil {
		return Report{}, err
	}
	defer s.release()
	wait, cancel := context.WithTimeout(ctx, s.opts.Timeout)
	defer cancel()
	for {
		if r, ok := s.PollReport(); ok {
			return r, nil
		}
		cmd, err := s.readCommand(wait)
		if err != nil {
			return Report{}, err
		}
		if cmd.IsReport() {
			if err := s.handleReport(wait, cmd); err != nil {
				return Report{}, err
			}
		}
	}
}
