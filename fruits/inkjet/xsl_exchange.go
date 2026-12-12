package inkjet

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
)

const maxXSLReply = 65536

// QueryXSL exchanges one complete XQUERY request on a command stream.
// Exclusive access and transport deadlines are the caller's responsibility.
// Use a distinct stream for active push.
func QueryXSL(stream io.ReadWriter, request []byte) (XSLQueryResult, error) {
	p, err := exchangeXSL(stream, request, "XQUERY")
	if err != nil {
		return XSLQueryResult{}, err
	}
	return ParseXSLQuery(string(p))
}

// SetXSL sends a complete XSET request and verifies the device ACK. It never
// retries a write; a transport failure does not imply that no settings changed.
func SetXSL(stream io.ReadWriter, request []byte) error {
	p, err := exchangeXSL(stream, request, "XSET")
	if err != nil {
		return err
	}
	a := ParseXSLAck(string(p))
	if !a.StartUEL || !a.EndUEL || !a.Set || !a.OK {
		return fmt.Errorf("invalid or failed XSL set response: %+v", a)
	}
	return nil
}

func exchangeXSL(stream io.ReadWriter, p []byte, kind string) ([]byte, error) {
	if stream == nil || !bytes.HasPrefix(p, []byte(XSLStreamOpen+"@PJL "+kind+" START\r\n")) ||
		!bytes.HasSuffix(p, []byte("@PJL "+kind+" END\r\n"+UEL)) {
		return nil, fmt.Errorf("invalid %s command", kind)
	}
	n, err := stream.Write(p)
	if err != nil {
		return nil, err
	}
	if n != len(p) {
		return nil, io.ErrShortWrite
	}
	response := make([]byte, 0, 1024)
	var chunk [4096]byte
	for len(response) < maxXSLReply {
		n, err := stream.Read(chunk[:min(len(chunk), maxXSLReply-len(response))])
		if n > 0 {
			start := max(len(response)-len(UEL)+1, len(UEL))
			response = append(response, chunk[:n]...)
			if len(response) >= len(UEL) && !bytes.HasPrefix(response, []byte(UEL)) {
				return nil, errors.New("XSL response is missing its start delimiter")
			}
			if start < len(response) {
				if end := bytes.Index(response[start:], []byte(UEL)); end >= 0 {
					return response[:start+end+len(UEL)], nil
				}
			}
		}
		if errors.Is(err, io.EOF) {
			return nil, io.ErrUnexpectedEOF
		}
		if err != nil {
			return nil, err
		}
		if n == 0 {
			return nil, io.ErrNoProgress
		}
	}
	return nil, errors.New("XSL response exceeds limit")
}

func (r RealtimeStatus) clone() RealtimeStatus {
	r.Device.FaultCode = copyStatusValue(r.Device.FaultCode)
	r.Job.ID = copyStatusValue(r.Job.ID)
	r.Page.ID = copyStatusValue(r.Page.ID)
	r.Page.Copies = copyStatusValue(r.Page.Copies)
	if r.Consumables != nil {
		ink := *r.Consumables
		for i, v := range ink.Ink {
			ink.Ink[i] = copyStatusValue(v)
		}
		r.Consumables = &ink
	}
	if r.Battery != nil {
		battery := *r.Battery
		battery.Percent = copyStatusValue(battery.Percent)
		r.Battery = &battery
	}
	return r
}

func copyStatusValue[T any](v *T) *T {
	if v == nil {
		return nil
	}
	out := *v
	return &out
}

// ReadXSLPush reads active-push events until EOF or a stream/callback error.
// It receives a snapshot for each recognized event; unrecognized lines are
// ignored. Close the stream or set a read deadline to interrupt a blocked read.
func ReadXSLPush(stream io.Reader, onStatus func(RealtimeStatus) error) error {
	if stream == nil || onStatus == nil {
		return errors.New("XSL status stream and callback are required")
	}
	var status RealtimeStatus
	scan := bufio.NewScanner(stream)
	scan.Buffer(make([]byte, 1024), maxXSLReply)
	for scan.Scan() {
		// Some models concatenate frames without a newline after the UEL.
		lines := scan.Text()
		for lines != "" {
			var line string
			line, lines, _ = strings.Cut(lines, UEL)
			if status.ApplyPush(line) {
				if err := onStatus(status.clone()); err != nil {
					return err
				}
			}
		}
	}
	return scan.Err()
}
