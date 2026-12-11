package rgb

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultPageSize    = 509
	DefaultPacketDelay = 10 * time.Millisecond
	packetOverhead     = 3
	resendHeader       = "BITMAP_SN_RESEND "
)

type Writer interface {
	// Write sends all bytes or returns an error; it must not retain data.
	Write(context.Context, []byte) error
}

// ImageTransfer owns the encoded image and caches dimensions and the initial
// header. It is immutable and can be reused when firmware asks for a resend.
type ImageTransfer struct {
	data     []byte
	header   string
	pageSize int
	pages    int
}

func NewImageTransfer(data []byte, opts ImageOptions, pageSize int) (*ImageTransfer, error) {
	if pageSize <= 0 || pageSize > math.MaxUint16-packetOverhead {
		return nil, fmt.Errorf("invalid RGB page size %d", pageSize)
	}
	if len(data) == 0 {
		return nil, errors.New("empty RGB transfer image")
	}
	pages := (len(data)-1)/pageSize + 1
	if pages > math.MaxUint16+1 {
		return nil, fmt.Errorf("RGB image needs %d packets, exceeding 16-bit sequence space", pages)
	}
	size, err := imageSize(data, opts)
	if err != nil {
		return nil, err
	}
	header := appendImageFields([]byte("BITMAP_SN "), size, len(data), opts)
	header = appendNumbers(append(header, ','), pages, pageSize+packetOverhead)
	return &ImageTransfer{data: slices.Clone(data), header: string(header), pageSize: pageSize, pages: pages}, nil
}

func (t *ImageTransfer) PageSize() int    { return t.pageSize }
func (t *ImageTransfer) PacketSize() int  { return t.pageSize + packetOverhead }
func (t *ImageTransfer) PacketCount() int { return t.pages }

// AppendHeader appends the standalone BITMAP_SN header plus CRLF. Send instead
// uses a comma to delimit the header from the first binary packet.
func (t *ImageTransfer) AppendHeader(dst []byte) []byte {
	return append(append(dst, t.header...), '\r', '\n')
}

// AppendPacket appends the big-endian zero-based sequence, data, and data XOR.
func (t *ImageTransfer) AppendPacket(dst []byte, index int) ([]byte, error) {
	if index < 0 || index >= t.pages {
		return dst, fmt.Errorf("RGB packet %d is outside the transfer", index)
	}
	start := index * t.pageSize
	chunk := t.data[start : start+min(len(t.data)-start, t.pageSize)]
	var checksum byte
	for _, b := range chunk {
		checksum ^= b
	}
	dst = slices.Grow(dst, len(chunk)+packetOverhead)
	dst = binary.BigEndian.AppendUint16(dst, uint16(index))
	dst = append(dst, chunk...)
	return append(dst, checksum), nil
}

func (t *ImageTransfer) Send(ctx context.Context, w Writer, delay time.Duration) error {
	return t.send(ctx, w, t.header+",", 0, delay)
}

func (t *ImageTransfer) Resend(ctx context.Context, w Writer, from int, delay time.Duration) error {
	return t.send(ctx, w, resendHeader, from, delay)
}

func (t *ImageTransfer) send(ctx context.Context, w Writer, header string, from int, delay time.Duration) error {
	if w == nil || from < 0 || from >= t.pages || delay < 0 {
		return errors.New("invalid RGB transfer parameters")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := w.Write(ctx, []byte(header)); err != nil {
		return fmt.Errorf("write RGB transfer header: %w", err)
	}
	buf := make([]byte, 0, min(t.pageSize, len(t.data))+packetOverhead)
	var pacing *time.Timer
	for index := from; index < t.pages; index++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		buf, _ = t.AppendPacket(buf[:0], index)
		if err := w.Write(ctx, buf); err != nil {
			return fmt.Errorf("write RGB packet %d: %w", index, err)
		}
		if delay > 0 {
			if pacing == nil {
				pacing = time.NewTimer(delay)
				defer pacing.Stop()
			} else {
				pacing.Reset(delay)
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-pacing.C:
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return w.Write(ctx, []byte("\r\n"))
}

// ParseResendRequest locates a complete resend message in device output.
// Notifications with no request return ok=false. Packet indices are unsigned.
func ParseResendRequest(message string) (index int, ok bool, err error) {
	for j := 0; j+len(resendHeader) <= len(message); j++ {
		if message[j] != 'B' && message[j] != 'b' {
			continue
		}
		if !strings.EqualFold(message[j:j+len(resendHeader)], resendHeader) {
			continue
		}
		n := message[j+len(resendHeader):]
		count := 0
		for count < len(n) && n[count] >= '0' && n[count] <= '9' {
			count++
		}
		if count == 0 {
			continue
		}
		value, err := strconv.ParseUint(n[:count], 10, 16)
		if err != nil {
			return 0, false, fmt.Errorf("RGB resend packet index exceeds 16-bit sequence space")
		}
		return int(value), true, nil
	}
	return 0, false, nil
}
