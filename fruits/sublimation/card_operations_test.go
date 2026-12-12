package sublimation

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"testing"
	"time"
)

func quickCardOptions() CardOperationOptions {
	return CardOperationOptions{PollInterval: time.Nanosecond, Timeout: time.Second}
}

func (s *jobScript) cardPreflight(pos CardPosition) {
	s.status(StatusReady, 2)
	s.position(pos)
}

func (s *jobScript) move(target MoveTarget) {
	pos, ext, _ := target.position()
	first, _ := BuildMoveCardTo(ext, 0, 0)
	s.command(first)
	s.status(StatusReady, 2)
	s.position(pos)
	second, _ := BuildMoveCardTo(ext, 0, 1)
	s.command(second)
}

func TestCardMoveTargetsAndMagneticTransition(t *testing.T) {
	for _, target := range []MoveTarget{MoveToRFID, MoveToContact, MoveToMagReady, MoveToMagFinish} {
		s := jobScript{t: t}
		s.cardPreflight(CardAtPrint)
		s.move(target)
		if err := s.client().MoveCard(context.Background(), target, false, quickCardOptions()); err != nil || s.next != len(s.steps) {
			t.Fatalf("target %d: %v", target, err)
		}
	}
	s := jobScript{t: t}
	s.cardPreflight(CardAtMagReady)
	s.move(MoveToMagFinish)
	s.move(MoveToContact)
	if err := s.client().MoveCard(context.Background(), MoveToContact, false, quickCardOptions()); err != nil {
		t.Fatal(err)
	}
	s = jobScript{t: t}
	s.cardPreflight(CardAtRFID)
	if err := s.client().MoveCard(context.Background(), MoveToRFID, false, quickCardOptions()); err != nil {
		t.Fatal(err)
	}
}

func TestCardInjectAndFlipRestorePosition(t *testing.T) {
	s := jobScript{t: t}
	s.cardPreflight(CardAbsent)
	setting := frame(GetCardSetting, 32)
	binary.LittleEndian.PutUint16(setting[22:], 2)
	s.query(GetCardSetting, setting)
	s.command(BuildInjectCard())
	s.move(MoveToRFID)
	if err := s.client().InjectCard(context.Background(), MoveToRFID, quickCardOptions()); err != nil {
		t.Fatal(err)
	}
	s = jobScript{t: t}
	s.cardPreflight(CardAtRFID)
	addons := frame(GetMaintainSetting4, 32)
	addons[13] = 1
	s.query(GetMaintainSetting4, addons)
	s.command(BuildMoveCardBack(0, false, false, 0))
	s.status(StatusReady, 2)
	s.position(CardAtPrint)
	s.command(BuildMoveCardBack(0, false, false, 1))
	s.command(BuildFlipCard())
	s.move(MoveToRFID)
	if err := s.client().FlipCard(context.Background(), quickCardOptions()); err != nil {
		t.Fatal(err)
	}
}

func TestCardEjectAndRecycleHeldCard(t *testing.T) {
	s := jobScript{t: t}
	s.cardPreflight(CardAtPrint)
	s.command(BuildEjectCard(false))
	s.status(StatusReady, 2)
	s.position(CardAbsent)
	if err := s.client().EjectCard(context.Background(), false, ExitConfigured, quickCardOptions()); err != nil {
		t.Fatal(err)
	}
	s = jobScript{t: t}
	s.command(BuildEjectCard(true))
	if err := s.client().EjectCard(context.Background(), true, ExitConfigured, quickCardOptions()); err != nil {
		t.Fatal(err)
	}
	s = jobScript{t: t}
	s.status(StatusHold, 2)
	sensor := frame(GetPrinterSensor, 8)
	binary.BigEndian.PutUint32(sensor[9:], uint32(SensorBackClip))
	s.query(GetPrinterSensor, sensor)
	s.command(BuildRecycleCard(true))
	s.status(StatusReady, 2)
	s.position(CardAbsent)
	if err := s.client().RecycleCard(context.Background(), true, quickCardOptions()); err != nil {
		t.Fatal(err)
	}
}

func TestCardOperationsRejectMissingMediaBeforeAction(t *testing.T) {
	for _, run := range []func(*Client) error{
		func(c *Client) error { return c.MoveCard(context.Background(), MoveToRFID, false, quickCardOptions()) },
		func(c *Client) error { return c.FlipCard(context.Background(), quickCardOptions()) },
		func(c *Client) error {
			return c.EjectCard(context.Background(), false, ExitConfigured, quickCardOptions())
		},
		func(c *Client) error { return c.RecycleCard(context.Background(), false, quickCardOptions()) },
	} {
		s := jobScript{t: t}
		s.cardPreflight(CardAbsent)
		if err := run(s.client()); err == nil || s.next != len(s.steps) {
			t.Fatalf("mechanical operation accepted missing card: %v", err)
		}
	}
	tr := &testTransport{}
	c, _ := NewClient(tr, 0, nil)
	if err := c.MoveCard(context.Background(), MoveTarget(99), false, quickCardOptions()); err == nil || len(tr.written) != 0 {
		t.Fatal("invalid target wrote commands")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := c.InjectCard(ctx, MoveToRFID, quickCardOptions()); !errors.Is(err, context.Canceled) || len(tr.written) != 0 {
		t.Fatal("canceled operation wrote commands")
	}
}

func TestSettingsUpdatePreservesReservedBytesAndSelector(t *testing.T) {
	prior := frame(GetCardSetting, 32)
	prior[30] = 173
	s := jobScript{t: t}
	s.query(GetCardSetting, prior)
	want, _ := BuildSetCardSettings(prior, CardSettings{StandardExit: 1})
	s.command(want)
	err := s.client().UpdateSettings(context.Background(), GetCardSetting, func(p []byte) ([]byte, error) { return BuildSetCardSettings(p, CardSettings{StandardExit: 1}) })
	if err != nil || !bytes.Equal(s.steps[1].write, want) || want[30] != 173 {
		t.Fatal(err)
	}
	s = jobScript{t: t}
	s.query(GetCardSetting, prior)
	err = s.client().UpdateSettings(context.Background(), GetCardSetting, func(p []byte) ([]byte, error) { p[1] = 'w'; p[3]++; return p, nil })
	if err == nil || s.next != 1 {
		t.Fatal("settings callback changed selector")
	}
}
