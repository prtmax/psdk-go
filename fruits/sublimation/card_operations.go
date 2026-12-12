package sublimation

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"time"
)

type MoveTarget byte

const (
	MoveToPrint MoveTarget = iota
	MoveToRFID
	MoveToContact
	MoveToMagReady
	MoveToMagFinish
)

func (t MoveTarget) position() (CardPosition, byte, bool) {
	switch t {
	case MoveToPrint:
		return CardAtPrint, 0, true
	case MoveToRFID:
		return CardAtRFID, 0, true
	case MoveToContact:
		return CardAtContact, 2, true
	case MoveToMagReady:
		return CardAtMagReady, 3, true
	case MoveToMagFinish:
		return CardAtMagFinish, 4, true
	default:
		return CardUnknown, 0, false
	}
}

type CardOperationOptions struct {
	Feed                  FeedMode
	PollInterval, Timeout time.Duration
}

func (c *Client) cardOperation(ctx context.Context, opts CardOperationOptions, run func(cardJob) error) error {
	if opts.Feed > FeedAuto || opts.PollInterval < 0 || opts.Timeout < 0 {
		return errors.New("invalid card operation options")
	}
	if err := c.acquire(ctx); err != nil {
		return err
	}
	defer c.release()
	return run(cardJob{c: c, poll: durationOr(opts.PollInterval, 500*time.Millisecond), movement: durationOr(opts.Timeout, 30*time.Second)})
}

func (j cardJob) cardPreflight(ctx context.Context, allowHold bool) (PrinterStatus, CardPosition, error) {
	s, err := j.status(ctx)
	if err != nil {
		return s, CardUnknown, err
	}
	if err = checkPrinter(s); err != nil {
		return s, CardUnknown, err
	}
	if s.PaperBox == 0 || s.RibbonBox == 0 || s.PaperBox != s.RibbonBox {
		return s, CardUnknown, errors.New("card operation requires matching installed paper and ribbon boxes")
	}
	if s.Main != StatusReady && s.Main != 0x4d000b01 && !(allowHold && s.Main == StatusHold) {
		return s, CardUnknown, fmt.Errorf("printer is not ready for card operation: %#08x", s.Main)
	}
	pos, err := j.position(ctx, s)
	if err == nil && !allowHold && (pos == CardAtFrontClip || pos == CardAtBackClip) {
		err = errors.New("remove held card before card operation")
	}
	return s, pos, err
}

func (j cardJob) moveTarget(ctx context.Context, target MoveTarget) error {
	pos, extension, ok := target.position()
	if !ok || target == MoveToPrint {
		return errors.New("invalid two-step card target")
	}
	for action := byte(0); action < 2; action++ {
		req, _ := BuildMoveCardTo(extension, 0, action)
		if err := j.command(ctx, req); err != nil {
			return err
		}
		if action == 0 {
			if err := j.waitPosition(ctx, pos); err != nil {
				return err
			}
		}
	}
	return nil
}

// InjectCard and other mechanical operations hold the connection gate for the
// entire status/action/poll sequence. A lost acknowledgement is never replayed.
func (c *Client) InjectCard(ctx context.Context, target MoveTarget, opts CardOperationOptions) error {
	if _, _, ok := target.position(); !ok {
		return errors.New("invalid card target")
	}
	return c.cardOperation(ctx, opts, func(j cardJob) error {
		_, pos, err := j.cardPreflight(ctx, false)
		if err != nil {
			return err
		}
		if pos != CardAbsent {
			return errors.New("card is already inside the printer")
		}
		if err := j.inject(ctx, opts.Feed); err != nil {
			return err
		}
		if target == MoveToPrint {
			return j.moveBack(ctx, 0, false, false)
		}
		return j.moveTarget(ctx, target)
	})
}

func (j cardJob) inject(ctx context.Context, feed FeedMode) error {
	inject := func() error { return j.command(ctx, BuildInjectCard()) }
	if feed != FeedConfigured {
		return j.withCardSetting(ctx, 22, uint16(feed-1), inject)
	}
	p, err := j.readCardSetting(ctx)
	if err != nil {
		return err
	}
	switch binary.LittleEndian.Uint16(p[22:]) {
	case 0, 1:
		addons, err := j.addons(ctx)
		if err != nil {
			return err
		}
		if addons[16] != 1 {
			return errors.New("configured card feeder is not installed")
		}
		flags, err := j.sensors(ctx)
		if err != nil {
			return err
		}
		if flags&SensorFeederHasCard == 0 {
			return errors.New("configured card feeder is empty")
		}
	case 2:
	default:
		return errors.New("unknown configured card feed mode")
	}
	return inject()
}

func (c *Client) MoveCard(ctx context.Context, target MoveTarget, allowAutoInject bool, opts CardOperationOptions) error {
	expected, _, ok := target.position()
	if !ok {
		return errors.New("invalid card target")
	}
	return c.cardOperation(ctx, opts, func(j cardJob) error {
		_, pos, err := j.cardPreflight(ctx, false)
		if err != nil {
			return err
		}
		if pos == expected {
			return nil
		}
		if pos == CardAbsent {
			if !allowAutoInject {
				return errors.New("no card inside printer")
			}
			if err := j.inject(ctx, opts.Feed); err != nil {
				return err
			}
			if target == MoveToPrint {
				return j.moveBack(ctx, 0, false, false)
			}
			return j.moveTarget(ctx, target)
		}
		if target == MoveToPrint {
			return j.prepare(ctx, pos, opts.Feed)
		}
		if pos == CardAtMagReady {
			if err := j.moveTarget(ctx, MoveToMagFinish); err != nil {
				return err
			}
			if target == MoveToMagFinish {
				return nil
			}
		}
		return j.moveTarget(ctx, target)
	})
}

func (j cardJob) moveBack(ctx context.Context, position byte, force, flip bool) error {
	if err := j.command(ctx, BuildMoveCardBack(position, force, flip, 0)); err != nil {
		return err
	}
	if err := j.waitPosition(ctx, CardAtPrint); err != nil {
		return err
	}
	return j.command(ctx, BuildMoveCardBack(position, force, flip, 1))
}

func (c *Client) MoveCardBack(ctx context.Context, position byte, force, flip bool, opts CardOperationOptions) error {
	return c.cardOperation(ctx, opts, func(j cardJob) error { return j.moveBack(ctx, position, force, flip) })
}

func (c *Client) FlipCard(ctx context.Context, opts CardOperationOptions) error {
	return c.cardOperation(ctx, opts, func(j cardJob) error {
		_, origin, err := j.cardPreflight(ctx, false)
		if err != nil {
			return err
		}
		if origin == CardAbsent || origin == CardUnknown {
			return errors.New("no card at a known position to flip")
		}
		addons, err := j.addons(ctx)
		if err != nil {
			return err
		}
		if addons[13] != 1 {
			return errors.New("card flipper is not installed")
		}
		if err := j.prepare(ctx, origin, opts.Feed); err != nil {
			return err
		}
		if err := j.command(ctx, BuildFlipCard()); err != nil {
			return err
		}
		switch origin {
		case CardAtContact:
			return j.moveTarget(ctx, MoveToContact)
		case CardAtRFID:
			return j.moveTarget(ctx, MoveToRFID)
		case CardAtMagReady:
			return j.moveTarget(ctx, MoveToMagReady)
		case CardAtMagFinish:
			return j.moveTarget(ctx, MoveToMagFinish)
		default:
			return j.waitPosition(ctx, origin)
		}
	})
}

func (c *Client) RecycleCard(ctx context.Context, fromClip bool, opts CardOperationOptions) error {
	return c.cardOperation(ctx, opts, func(j cardJob) error {
		s, pos, err := j.cardPreflight(ctx, true)
		if err != nil {
			return err
		}
		if s.Main != StatusHold && pos != CardAtFrontClip && pos != CardAtBackClip {
			return errors.New("no held card to recycle")
		}
		if err := j.command(ctx, BuildRecycleCard(fromClip)); err != nil {
			return err
		}
		return j.waitPosition(ctx, CardAbsent)
	})
}

func (c *Client) EjectCard(ctx context.Context, hold bool, exit ExitDirection, opts CardOperationOptions) error {
	if exit > ExitHorizontal {
		return errors.New("invalid card exit")
	}
	return c.cardOperation(ctx, opts, func(j cardJob) error {
		pos := CardUnknown
		if !hold {
			_, current, err := j.cardPreflight(ctx, true)
			if err != nil {
				return err
			}
			pos = current
			if pos == CardAbsent || pos == CardUnknown {
				return errors.New("no card at a known position to eject")
			}
		}
		held := pos == CardAtFrontClip || pos == CardAtBackClip
		eject := func() error {
			if !hold && !held {
				if err := j.prepare(ctx, pos, opts.Feed); err != nil {
					return err
				}
			}
			return j.command(ctx, BuildEjectCard(hold))
		}
		var err error
		if exit != ExitConfigured && !held {
			err = j.withCardSetting(ctx, 14, uint16(exit-1), eject)
		} else {
			err = eject()
		}
		if err != nil || hold {
			return err
		}
		return j.waitPosition(ctx, CardAbsent, CardAtFrontClip, CardAtBackClip)
	})
}

// Query returns a complete validated protocol frame for typed or future selectors.
func (c *Client) Query(ctx context.Context, op Opcode) ([]byte, error) {
	req, err := BuildQuery(op)
	if err != nil {
		return nil, err
	}
	return c.Exchange(ctx, req, ExchangeOptions{})
}

// UpdateSettings serializes read/modify/write and retains reserved fields. The
// callback receives an owned frame; use the BuildSet functions to validate it.
func (c *Client) UpdateSettings(ctx context.Context, op Opcode, build func([]byte) ([]byte, error)) error {
	if build == nil || len(op) != 4 || op[1] != 'r' {
		return errors.New("settings builder required")
	}
	if err := c.acquire(ctx); err != nil {
		return err
	}
	defer c.release()
	j := cardJob{c: c}
	prior, err := j.query(ctx, op)
	if err != nil {
		return err
	}
	request, err := build(prior)
	if err != nil {
		return err
	}
	if len(request) < 8 || request[0] != op[0] || request[1] != 'w' || request[2] != op[2] || request[3] != op[3] || binary.LittleEndian.Uint32(request[4:]) != uint32(len(request)-8) {
		return errors.New("settings builder changed the command selector")
	}
	return j.command(ctx, request)
}
