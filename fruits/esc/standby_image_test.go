package esc

import (
	"encoding/hex"
	"errors"
	"io"
	"testing"
)

type standbySessionFixture struct {
	writes []string
	ack    []byte
	reject bool
}

func (s *standbySessionFixture) Write(p []byte) (int, error) {
	if len(s.ack) > 0 {
		return 0, errors.New("wrote before consuming previous ACK")
	}
	s.writes = append(s.writes, hex.EncodeToString(p))
	var status byte
	if s.reject && p[3] == 1 {
		status = 9
	}
	s.ack = []byte{0x10, 0xff, 0x36, p[3], 0xa5, 2, 1, 0, status, status, 0x5a}
	return len(p), nil
}

func (s *standbySessionFixture) Read(p []byte) (int, error) {
	if len(s.ack) == 0 {
		return 0, io.EOF
	}
	n := copy(p, s.ack[:min(2, len(s.ack))])
	s.ack = s.ack[n:]
	return n, nil
}

func TestStandbyImageWireAndACKs(t *testing.T) {
	image := []byte{0xff, 0x80, 0x0d, 0x0a, 0x5a}
	s := &standbySessionFixture{}
	if err := UploadStandbyImage(s, image, 3); err != nil {
		t.Fatal(err)
	}
	wants := []string{
		"10ff3600a501040005000000055a",
		"10ff3601a501070000000300ff800d8f5a",
		"10ff3601a5010600010002000a5a675a",
		"10ff3602a5010300010000015a",
	}
	if len(s.writes) != len(wants) {
		t.Fatalf("wrong frame count: %v", s.writes)
	}
	for i, want := range wants {
		if s.writes[i] != want {
			t.Fatalf("frame %d: want %s, got %s", i, want, s.writes[i])
		}
	}
	s = &standbySessionFixture{reject: true}
	err := UploadStandbyImage(s, image, 3)
	var status StandbyImageStatusError
	if len(s.writes) != 2 || !errors.As(err, &status) || status.Status != 9 {
		t.Fatalf("continued after rejected fragment: %v, %v", s.writes, err)
	}
	if err := UploadStandbyImage(s, make([]byte, 65537), 1); err == nil {
		t.Fatal("accepted an upload that would wrap its fragment sequence")
	}
}

func TestStandbyImageRejectsMalformedACK(t *testing.T) {
	for _, at := range []int{0, 3, 4, 5, 6, 9, 10} {
		ack := []byte{0x10, 0xff, 0x36, 0, 0xa5, 2, 1, 0, 0, 0, 0x5a}
		ack[at] ^= 1
		if err := readStandbyACK(&standbySessionFixture{ack: ack}, standbyStart); err == nil {
			t.Fatalf("accepted invalid ACK field at %d", at)
		}
	}
}
