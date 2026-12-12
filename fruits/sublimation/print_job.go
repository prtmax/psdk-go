package sublimation

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"time"
)

type FeedMode byte

const (
	FeedConfigured FeedMode = iota
	FeedFront
	FeedRear
	FeedAuto
)

type ExitDirection byte

const (
	ExitConfigured ExitDirection = iota
	ExitFront
	ExitRear
	ExitHorizontal
)

type PrintJobOptions struct {
	Page                 CardPageOptions
	Feed                 FeedMode
	Exit                 ExitDirection
	HoldOnEject          bool
	RequireMatchingBoxes bool
	PollInterval         time.Duration // Zero uses 500 ms.
	CacheTimeout         time.Duration // Zero uses 30 s.
	MechanicalTimeout    time.Duration // Zero uses 30 s.
	PrintTimeout         time.Duration // Zero uses 3 min per side.
}

type PrintJobResult struct {
	PagesPrinted     int // Confirmed sides, even when a later step fails.
	BytesTransferred int // Acknowledged setting and data bytes.
}

// PrintCard encodes both sides before feeding media and serializes all work
// on the connection. It never retries a mechanical action or a plane write.
func (c *Client) PrintCard(ctx context.Context, front CardPage, back *CardPage, opts PrintJobOptions) (PrintJobResult, error) {
	var result PrintJobResult
	if opts.Feed > FeedAuto || opts.Exit > ExitHorizontal || opts.PollInterval < 0 ||
		opts.CacheTimeout < 0 || opts.MechanicalTimeout < 0 || opts.PrintTimeout < 0 {
		return result, errors.New("invalid sublimation job options")
	}
	if err := c.acquire(ctx); err != nil {
		return result, err
	}
	defer c.release()
	j := cardJob{
		c: c, poll: durationOr(opts.PollInterval, 500*time.Millisecond),
		movement: durationOr(opts.MechanicalTimeout, 30*time.Second),
	}
	pos, ribbon, err := j.preflight(ctx, back != nil, opts.RequireMatchingBoxes)
	if err != nil {
		return result, fmt.Errorf("card preflight: %w", err)
	}
	if opts.Page.Ribbon == 0 {
		opts.Page.Ribbon = ribbon
	}
	pages := make([]EncodedCardPage, 1, 2)
	pages[0], err = EncodeCardPage(ctx, front, opts.Page)
	if err != nil {
		return result, fmt.Errorf("encode front side: %w", err)
	}
	if back != nil {
		// The flipper presents the reverse side as the next front-side pass.
		opts.Page.Side = 0
		p, err := EncodeCardPage(ctx, *back, opts.Page)
		if err != nil {
			return result, fmt.Errorf("encode back side: %w", err)
		}
		pages = append(pages, p)
	}
	if err := j.prepare(ctx, pos, opts.Feed); err != nil {
		return result, fmt.Errorf("prepare card: %w", err)
	}
	for i, page := range pages {
		if i != 0 {
			if err := j.command(ctx, BuildFlipCard()); err != nil {
				return result, fmt.Errorf("flip card: %w", err)
			}
			if err := j.waitPosition(ctx, CardAtPrint); err != nil {
				return result, fmt.Errorf("position flipped card: %w", err)
			}
		}
		for _, plane := range page.Planes {
			if err := j.pollStatus(ctx, durationOr(opts.CacheTimeout, 30*time.Second), false, func(s PrinterStatus) (bool, error) {
				return s.CacheSlots > 0, nil
			}); err != nil {
				return result, fmt.Errorf("wait for plane cache: %w", err)
			}
			if len(plane.Setting) != 0 {
				if err := j.command(ctx, plane.Setting); err != nil {
					return result, fmt.Errorf("send plane %v settings: %w", plane.Name, err)
				}
				result.BytesTransferred += len(plane.Setting)
			}
			timeout := 5 * time.Second
			if len(plane.Data) > 65536 {
				timeout = 45 * time.Second
			}
			if _, err := c.exchangeLocked(ctx, plane.Data, MaxBulkChunkSize, ExchangeOptions{Timeout: timeout}, nil); err != nil {
				return result, fmt.Errorf("send plane %v data: %w", plane.Name, err)
			}
			result.BytesTransferred += len(plane.Data)
		}
		if err := j.pollStatus(ctx, durationOr(opts.PrintTimeout, 3*time.Minute), true, func(s PrinterStatus) (bool, error) {
			return s.Main == StatusReady && s.CacheSlots >= 2, nil
		}); err != nil {
			return result, fmt.Errorf("finish side %d: %w", i+1, err)
		}
		result.PagesPrinted++
	}
	eject := func() error { return j.command(ctx, BuildEjectCard(opts.HoldOnEject)) }
	if opts.Exit != ExitConfigured {
		err = j.withCardSetting(ctx, 14, uint16(opts.Exit-1), eject)
	} else {
		err = eject()
	}
	if err == nil && !opts.HoldOnEject {
		err = j.waitPosition(ctx, CardAbsent, CardAtFrontClip, CardAtBackClip)
	}
	if err != nil {
		return result, fmt.Errorf("eject card: %w", err)
	}
	return result, nil
}

type cardJob struct {
	c              *Client
	poll, movement time.Duration
}

func (j cardJob) query(ctx context.Context, op Opcode) ([]byte, error) {
	req, _ := BuildQuery(op)
	return j.c.exchangeLocked(ctx, req, len(req), ExchangeOptions{}, nil)
}

func (j cardJob) command(ctx context.Context, req []byte) error {
	_, err := j.c.exchangeLocked(ctx, req, len(req), ExchangeOptions{}, nil)
	return err
}

func (j cardJob) status(ctx context.Context) (PrinterStatus, error) {
	p, err := j.query(ctx, GetPrinterStatus)
	if err != nil {
		return PrinterStatus{}, err
	}
	return DecodePrinterStatus(p)
}

func (j cardJob) sensors(ctx context.Context) (PrinterSensors, error) {
	p, err := j.query(ctx, GetPrinterSensor)
	if err != nil {
		return 0, err
	}
	return DecodePrinterSensors(p)
}

func (j cardJob) position(ctx context.Context, s PrinterStatus) (CardPosition, error) {
	if s.Main == StatusHold {
		flags, err := j.sensors(ctx)
		switch {
		case err != nil:
			return CardUnknown, err
		case flags&SensorBackClip != 0:
			return CardAtBackClip, nil
		case flags&SensorFrontClip != 0:
			return CardAtFrontClip, nil
		default:
			return CardUnknown, nil
		}
	}
	p, err := j.query(ctx, GetCardPosition)
	if err != nil {
		return CardUnknown, err
	}
	return DecodeCardPosition(p)
}

func (j cardJob) preflight(ctx context.Context, duplex, sameBoxes bool) (CardPosition, Ribbon, error) {
	s, err := j.status(ctx)
	if err != nil {
		return CardUnknown, 0, err
	}
	if err := checkPrinter(s); err != nil {
		return CardUnknown, 0, err
	}
	switch {
	case s.Main == StatusHold:
		return CardUnknown, 0, errors.New("remove the held card before printing")
	case s.Main == StatusSetup:
		return CardUnknown, 0, errors.New("exit printer setup mode before printing")
	case s.Main != StatusReady:
		return CardUnknown, 0, fmt.Errorf("printer is not ready: %#08x", s.Main)
	case s.PaperBox < 1 || s.PaperBox > 3 || s.RibbonBox < 1 || s.RibbonBox > 3:
		return CardUnknown, 0, errors.New("paper box or ribbon box is missing")
	case sameBoxes && s.PaperBox != s.RibbonBox:
		return CardUnknown, 0, errors.New("paper and ribbon box sizes do not match")
	}
	pos, err := j.position(ctx, s)
	if err != nil {
		return CardUnknown, 0, err
	}
	switch pos {
	case CardAtFrontClip, CardAtBackClip, CardUnknown:
		return CardUnknown, 0, fmt.Errorf("card position %d is not safe for printing", pos)
	}
	info, err := j.query(ctx, GetConsumablesInfo)
	if err != nil {
		return CardUnknown, 0, err
	}
	ribbon, err := j.query(ctx, GetConsumablesSetting)
	if err != nil {
		return CardUnknown, 0, err
	}
	consumables, err := DecodeConsumablesInfo(info, ribbon)
	if err != nil {
		return CardUnknown, 0, err
	}
	if duplex {
		addons, err := j.addons(ctx)
		if err != nil {
			return CardUnknown, 0, err
		}
		if addons[13] != 1 {
			return CardUnknown, 0, errors.New("two-sided printing requires a flipper")
		}
	}
	return pos, consumables.Ribbon, nil
}

func (j cardJob) addons(ctx context.Context) ([]byte, error) {
	p, err := j.query(ctx, GetMaintainSetting4)
	if err != nil {
		return nil, err
	}
	return p, validateReply(p, GetMaintainSetting4, 40)
}

func (j cardJob) prepare(ctx context.Context, pos CardPosition, feed FeedMode) error {
	switch pos {
	case CardAtPrint:
		return nil
	case CardAbsent:
		inject := func() error { return j.command(ctx, BuildInjectCard()) }
		if feed != FeedConfigured {
			if err := j.withCardSetting(ctx, 22, uint16(feed-1), inject); err != nil {
				return err
			}
		} else {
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
				sensors, err := j.sensors(ctx)
				if err != nil {
					return err
				}
				if sensors&SensorFeederHasCard == 0 {
					return errors.New("configured card feeder is empty")
				}
			case 2:
			default:
				return errors.New("unknown configured card feed mode")
			}
			if err := inject(); err != nil {
				return err
			}
		}
	case CardAtMagReady:
		for action := range byte(2) {
			req, _ := BuildMoveCardTo(4, 0, action)
			if err := j.command(ctx, req); err != nil {
				return err
			}
			if action == 0 {
				if err := j.waitPosition(ctx, CardAtMagFinish); err != nil {
					return err
				}
			}
		}
	case CardAtContact, CardAtRFID, CardAt3In1, CardAtMagFinish:
	default:
		return fmt.Errorf("cannot move card from position %d to print", pos)
	}
	if err := j.command(ctx, BuildMoveCardBack(0, false, false, 0)); err != nil {
		return err
	}
	if err := j.waitPosition(ctx, CardAtPrint); err != nil {
		return err
	}
	return j.command(ctx, BuildMoveCardBack(0, false, false, 1))
}

func (j cardJob) withCardSetting(ctx context.Context, offset int, value uint16, action func() error) (err error) {
	p, err := j.readCardSetting(ctx)
	if err != nil {
		return err
	}
	original := binary.LittleEndian.Uint16(p[offset:])
	if original == value {
		return action()
	}
	p[1] = 'w'
	update := slices.Clone(p)
	binary.LittleEndian.PutUint16(update[offset:], value)
	// A failed ACK does not establish that the settings write failed.
	updateConfirmed := false
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), j.c.timeout)
		defer cancel()
		restoreErr := j.command(cleanup, p)
		if restoreErr == nil && !updateConfirmed {
			var restored []byte
			restored, restoreErr = j.readCardSetting(cleanup)
			if restoreErr == nil && binary.LittleEndian.Uint16(restored[offset:]) != original {
				restoreErr = errors.New("card setting readback still differs from the original")
			}
		}
		if restoreErr != nil {
			err = errors.Join(err, fmt.Errorf("restore card settings: %w", restoreErr))
		}
	}()
	if err := j.command(ctx, update); err != nil {
		return err
	}
	updateConfirmed = true
	return action()
}

func (j cardJob) readCardSetting(ctx context.Context) ([]byte, error) {
	req, _ := BuildQuery(GetCardSetting)
	opts := ExchangeOptions{Match: func(request, reply []byte) bool {
		return len(reply) >= 24 && bytes.HasPrefix(reply, request[:4])
	}}
	return j.c.exchangeLocked(ctx, req, len(req), opts, nil)
}

func (j cardJob) waitPosition(ctx context.Context, accepted ...CardPosition) error {
	return j.pollStatus(ctx, j.movement, true, func(s PrinterStatus) (bool, error) {
		pos, err := j.position(ctx, s)
		return slices.Contains(accepted, pos), err
	})
}

func (j cardJob) pollStatus(ctx context.Context, timeout time.Duration, delayFirst bool, check func(PrinterStatus) (bool, error)) error {
	wait, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	timer := time.NewTimer(j.poll)
	defer timer.Stop()
	for delay := delayFirst; ; delay = true {
		if delay {
			select {
			case <-wait.Done():
				return wait.Err()
			case <-timer.C:
				timer.Reset(j.poll)
			}
		}
		s, err := j.status(wait)
		if err != nil {
			return err
		}
		if err := checkPrinter(s); err != nil {
			return err
		}
		done, err := check(s)
		if done || err != nil {
			return err
		}
	}
}

func checkPrinter(s PrinterStatus) error {
	if s.Error != NoError {
		return fmt.Errorf("printer reports error %#08x", s.Error)
	}
	if s.IsLowBattery() {
		return errors.New("printer battery is too low")
	}
	return nil
}

func durationOr(d, standard time.Duration) time.Duration {
	if d == 0 {
		return standard
	}
	return d
}
