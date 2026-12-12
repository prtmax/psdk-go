package sublimation

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"testing"
	"time"
)

type jobStep struct {
	write, reply []byte
	onWrite      func()
}

type jobScript struct {
	t     *testing.T
	steps []jobStep
	next  int
	reply []byte
}

func (s *jobScript) Write(ctx context.Context, p []byte, final bool) error {
	s.t.Helper()
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.next == len(s.steps) {
		s.t.Errorf("unexpected write %x", p[:min(len(p), 16)])
		return errors.New("unexpected command")
	}
	step := s.steps[s.next]
	if !bytes.Equal(p, step.write) || final != (step.reply != nil) {
		s.t.Errorf("write %d = %x (len=%d, final=%t), want %x (len=%d, final=%t)", s.next,
			p[:min(len(p), 16)], len(p), final, step.write[:min(len(step.write), 16)], len(step.write), step.reply != nil)
		return errors.New("write mismatch")
	}
	s.next++
	s.reply = step.reply
	if step.onWrite != nil {
		step.onWrite()
	}
	return nil
}

func (s *jobScript) Read(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p := s.reply
	s.reply = nil
	if p == nil {
		return nil, errors.New("read before last chunk")
	}
	return p, nil
}

func (s *jobScript) query(op Opcode, reply []byte) {
	p, _ := BuildQuery(op)
	s.steps = append(s.steps, jobStep{write: p, reply: reply})
}

func (s *jobScript) status(main uint32, cache byte) {
	p := frame(GetPrinterStatus, 32)
	binary.BigEndian.PutUint32(p[16:], main)
	binary.BigEndian.PutUint32(p[24:], NoError)
	p[37], p[39] = 9, cache
	s.query(GetPrinterStatus, p)
}

func (s *jobScript) position(pos CardPosition) {
	p := frame(GetCardPosition, 0)
	p[6] = byte(pos)
	s.query(GetCardPosition, p)
}

func (s *jobScript) preflight(pos CardPosition, ribbon Ribbon, duplex bool) {
	s.status(StatusReady, 2)
	s.position(pos)
	p := frame(GetConsumablesInfo, 32)
	p[26] = 99
	s.query(GetConsumablesInfo, p)
	p = frame(GetConsumablesSetting, 36)
	p[10] = byte(ribbon)
	s.query(GetConsumablesSetting, p)
	if duplex {
		p = frame(GetMaintainSetting4, 32)
		p[13] = 1
		s.query(GetMaintainSetting4, p)
	}
}

func (s *jobScript) command(p []byte) {
	s.steps = append(s.steps, jobStep{write: p, reply: frame(Opcode(p[:4]), 0)})
}

func (s *jobScript) page(encoded EncodedCardPage) {
	for _, plane := range encoded.Planes {
		s.status(StatusReady, 0)
		s.status(StatusReady, 1)
		if len(plane.Setting) != 0 {
			s.command(plane.Setting)
		}
		p := plane.Data
		for len(p) > MaxBulkChunkSize {
			s.steps = append(s.steps, jobStep{write: p[:MaxBulkChunkSize]})
			p = p[MaxBulkChunkSize:]
		}
		s.steps = append(s.steps, jobStep{write: p, reply: frame(Opcode(plane.Data[:4]), 0)})
	}
	s.status(StatusReady, 1)
	s.status(StatusReady, 2)
}

func (s *jobScript) client() *Client {
	c, err := NewClient(s, time.Second, nil)
	if err != nil {
		s.t.Fatal(err)
	}
	s.t.Cleanup(func() {
		if s.next != len(s.steps) {
			s.t.Errorf("only executed %d of %d scripted writes", s.next, len(s.steps))
		}
	})
	return c
}

func jobCard() CardPage {
	return CardPage{Width: 3, Height: 2, K: CardLayer{RGBA: referenceResin}}
}

func TestPrintCardDuplex(t *testing.T) {
	const side = 150
	pixels := make([]byte, side*side*4)
	for i := range pixels {
		pixels[i] = byte(i) ^ byte(i>>8)
	}
	page := CardPage{Width: side, Height: side, YMC: CardLayer{RGBA: pixels}}
	encoded, err := EncodeCardPage(context.Background(), page, CardPageOptions{Ribbon: RibbonYMCKO})
	if err != nil {
		t.Fatal(err)
	}
	if len(encoded.Planes[0].Data) <= MaxBulkChunkSize {
		t.Fatal("test must exercise multiple chunks")
	}
	s := jobScript{t: t}
	s.preflight(CardAtPrint, RibbonYMCKO, true)
	s.page(encoded)
	s.command(BuildFlipCard())
	s.status(StatusReady, 2)
	s.position(CardAtFlipper)
	s.status(StatusReady, 2)
	s.position(CardAtPrint)
	s.page(encoded)
	prior := frame(GetCardSetting, 32)
	prior[30] = 0x17
	s.query(GetCardSetting, prior)
	restore := bytes.Clone(prior)
	restore[1] = 'w'
	override := bytes.Clone(restore)
	override[14] = 1
	s.command(override)
	s.command(BuildEjectCard(false))
	s.command(restore)
	s.status(StatusHold, 2)
	p := frame(GetPrinterSensor, 5)
	binary.BigEndian.PutUint32(p[9:], uint32(SensorBackClip))
	s.query(GetPrinterSensor, p)
	got, err := s.client().PrintCard(context.Background(), page, &page, PrintJobOptions{Exit: ExitRear, PollInterval: time.Microsecond})
	if err != nil || got != (PrintJobResult{2, 2 * encoded.TotalBytes()}) {
		t.Fatalf("job = %+v, %v", got, err)
	}
}

func TestPrintCardFeedsAndRestoresBeforeTransport(t *testing.T) {
	s := jobScript{t: t}
	page := jobCard()
	opts := PrintJobOptions{Page: CardPageOptions{ResinCanvas: image.Pt(3, 2)}, Feed: FeedAuto, PollInterval: time.Microsecond}
	encoded, err := EncodeCardPage(context.Background(), page, CardPageOptions{Ribbon: RibbonBlack, ResinCanvas: opts.Page.ResinCanvas})
	if err != nil {
		t.Fatal(err)
	}
	s.preflight(CardAbsent, RibbonBlack, false)
	prior := frame(GetCardSetting, 32)
	s.query(GetCardSetting, prior)
	restore := bytes.Clone(prior)
	restore[1] = 'w'
	override := bytes.Clone(restore)
	override[22] = 2
	s.command(override)
	s.command(BuildInjectCard())
	s.command(restore)
	s.command(BuildMoveCardBack(0, false, false, 0))
	s.status(StatusReady, 2)
	s.position(CardAtPrint)
	s.command(BuildMoveCardBack(0, false, false, 1))
	s.page(encoded)
	s.command(BuildEjectCard(true))
	opts.HoldOnEject = true
	got, err := s.client().PrintCard(context.Background(), page, nil, opts)
	if err != nil || got != (PrintJobResult{1, encoded.TotalBytes()}) {
		t.Fatalf("job = %+v, %v", got, err)
	}
}

func TestPrintCardRestoresFeedAfterCancelAndDoesNotReplay(t *testing.T) {
	for _, atOverride := range []bool{false, true} {
		t.Run(fmt.Sprint(atOverride), func(t *testing.T) {
			s := jobScript{t: t}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			s.preflight(CardAbsent, RibbonBlack, false)
			prior := frame(GetCardSetting, 32)
			s.query(GetCardSetting, prior)
			restore := bytes.Clone(prior)
			restore[1] = 'w'
			override := bytes.Clone(restore)
			override[22] = 2
			s.command(override)
			if !atOverride {
				s.command(BuildInjectCard())
			}
			s.steps[len(s.steps)-1].onWrite = cancel
			s.command(restore)
			if atOverride {
				s.query(GetCardSetting, prior)
			}
			got, err := s.client().PrintCard(ctx, jobCard(), nil, PrintJobOptions{Feed: FeedAuto})
			if !errors.Is(err, context.Canceled) || got != (PrintJobResult{}) {
				t.Fatalf("job = %+v, %v", got, err)
			}
		})
	}
}

func TestPrintCardPreflightAndCacheTimeout(t *testing.T) {
	t.Run("hold", func(t *testing.T) {
		s := jobScript{t: t}
		s.status(StatusHold, 2)
		if _, err := s.client().PrintCard(context.Background(), jobCard(), nil, PrintJobOptions{}); err == nil {
			t.Fatal("accepted held card")
		}
	})
	t.Run("invalid back side", func(t *testing.T) {
		s := jobScript{t: t}
		s.preflight(CardAbsent, RibbonBlack, true)
		if _, err := s.client().PrintCard(context.Background(), jobCard(), &CardPage{}, PrintJobOptions{}); err == nil {
			t.Fatal("accepted invalid back side")
		}
	})
	t.Run("blocked cache", func(t *testing.T) {
		s := jobScript{t: t}
		s.preflight(CardAtPrint, RibbonBlack, false)
		s.status(StatusReady, 0)
		opts := PrintJobOptions{PollInterval: time.Hour, CacheTimeout: 50 * time.Millisecond}
		if _, err := s.client().PrintCard(context.Background(), jobCard(), nil, opts); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("wanted cache timeout, got %v", err)
		}
	})
}
