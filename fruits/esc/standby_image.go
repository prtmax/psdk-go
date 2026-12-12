package esc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
)

const DefaultStandbyFragmentSize = 1024

const (
	standbyStart byte = iota
	standbyData
	standbyEnd
)

const standbyHeader = "\x10\xff\x36"

func standbyChecksum(data []byte) (sum byte) {
	for _, b := range data {
		sum += b
	}
	return sum
}

func appendStandbyHeader(dst []byte, kind byte, length int) []byte {
	return binary.LittleEndian.AppendUint16(append(dst, 0x10, 0xff, 0x36, kind, 0xa5, 1), uint16(length))
}

func finishStandby(dst []byte, start int) []byte {
	return append(dst, standbyChecksum(dst[start+8:]), 0x5a)
}

func AppendStandbyImageStart(dst []byte, total uint32) ([]byte, error) {
	if total == 0 {
		return dst, errors.New("empty ESC standby image")
	}
	start := len(dst)
	dst = binary.LittleEndian.AppendUint32(appendStandbyHeader(dst, standbyStart, 4), total)
	return finishStandby(dst, start), nil
}

func AppendStandbyImageFragment(dst []byte, sequence uint16, fragment []byte) ([]byte, error) {
	if len(fragment) == 0 || len(fragment) > math.MaxUint16-4 {
		return dst, errors.New("invalid ESC standby image fragment size")
	}
	start := len(dst)
	dst = appendStandbyHeader(dst, standbyData, 4+len(fragment))
	dst = binary.LittleEndian.AppendUint16(dst, sequence)
	dst = binary.LittleEndian.AppendUint16(dst, uint16(len(fragment)))
	return finishStandby(append(dst, fragment...), start), nil
}

func AppendStandbyImageEnd(dst []byte, complete bool) []byte {
	start := len(dst)
	status := byte(1)
	if complete {
		status = 0
	}
	return finishStandby(append(appendStandbyHeader(dst, standbyEnd, 3), 1, 0, status), start)
}

// StandbyImageStatusError is a validated nonzero printer ACK status.
type StandbyImageStatusError struct{ Status byte }

func (e StandbyImageStatusError) Error() string {
	return fmt.Sprintf("ESC standby image rejected with status 0x%02x", e.Status)
}

func readStandbyACK(r io.Reader, kind byte) error {
	var ack [11]byte
	if _, err := io.ReadFull(r, ack[:8]); err != nil {
		return err
	}
	if !bytes.HasPrefix(ack[:], []byte(standbyHeader)) || ack[3] != kind || ack[4] != 0xa5 || ack[5] != 2 || binary.LittleEndian.Uint16(ack[6:]) != 1 {
		return errors.New("invalid ESC standby ACK header")
	}
	if _, err := io.ReadFull(r, ack[8:]); err != nil {
		return err
	}
	if ack[9] != ack[8] || ack[10] != 0x5a {
		return errors.New("invalid ESC standby ACK checksum or terminator")
	}
	if ack[8] != 0 {
		return StandbyImageStatusError{Status: ack[8]}
	}
	return nil
}

// UploadStandbyImage transmits printer-ready image data, waiting for each ACK
// before sending the next frame. The stream must belong exclusively to this
// upload and should enforce a timeout. On error no more packets are sent.
func UploadStandbyImage(stream io.ReadWriter, data []byte, fragmentSize int) error {
	if stream == nil || len(data) == 0 || uint64(len(data)) > math.MaxUint32 || fragmentSize < 1 || fragmentSize > math.MaxUint16-4 || (len(data)-1)/fragmentSize > math.MaxUint16 {
		return errors.New("invalid ESC standby upload options")
	}
	send := func(frame []byte, kind byte) error {
		n, err := stream.Write(frame)
		if err != nil {
			return err
		}
		if n != len(frame) {
			return io.ErrShortWrite
		}
		return readStandbyACK(stream, kind)
	}
	buf := make([]byte, 0, 14+min(fragmentSize, len(data)))
	frame, _ := AppendStandbyImageStart(buf, uint32(len(data)))
	if err := send(frame, standbyStart); err != nil {
		return fmt.Errorf("ESC standby start: %w", err)
	}
	for sequence := 0; len(data) > 0; sequence++ {
		n := min(fragmentSize, len(data))
		frame, _ = AppendStandbyImageFragment(buf, uint16(sequence), data[:n])
		if err := send(frame, standbyData); err != nil {
			return fmt.Errorf("ESC standby fragment %d: %w", sequence, err)
		}
		data = data[n:]
	}
	if err := send(AppendStandbyImageEnd(buf, true), standbyEnd); err != nil {
		return fmt.Errorf("ESC standby end: %w", err)
	}
	return nil
}
