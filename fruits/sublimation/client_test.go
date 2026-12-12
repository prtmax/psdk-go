package sublimation

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"testing"
)

type testTransport struct {
	written   [][]byte
	final     []bool
	read      [][]byte
	writeHook func()
}

func (t *testTransport) Write(ctx context.Context, p []byte, final bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	t.written = append(t.written, slices.Clone(p))
	t.final = append(t.final, final)
	if t.writeHook != nil {
		t.writeHook()
	}
	return nil
}
func (t *testTransport) Read(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(t.read) == 0 {
		return nil, io.EOF
	}
	p := t.read[0]
	t.read = t.read[1:]
	return p, nil
}

func TestExchangeBulkFragmentationAndMatching(t *testing.T) {
	request, _ := BuildFirmwareUpload([]byte("sample firmware"))
	ack, _ := AppendRPC(nil, "\x1c\x72\x46\x00", []byte{0})
	wrong, _ := AppendRPC(nil, "\x1c\x77\x46\x01", []byte{1})
	stale, _ := AppendRPC(nil, "\x1c\x77\x46\x00", []byte{0xff})
	tr := &testTransport{read: [][]byte{append(slices.Clone(wrong), ack[:5]...), append(slices.Clone(ack[5:]), stale...)}}
	var unsolicited [][]byte
	c, err := NewClient(tr, 0, func(p []byte) { unsolicited = append(unsolicited, p) })
	if err != nil {
		t.Fatal(err)
	}
	var progress []int
	r, err := c.ExchangeBulk(context.Background(), request, 9, ExchangeOptions{}, func(n, _ int) { progress = append(progress, n) })
	if err != nil || !bytes.Equal(r, ack) || !bytes.Equal(bytes.Join(tr.written, nil), request) || !slices.Equal(progress, []int{9, 18, 27, 36, 39}) || !slices.Equal(tr.final, []bool{false, false, false, false, true}) {
		t.Fatalf("bulk failed: %x %v; progress %v; final %v", r, err, progress, tr.final)
	}
	if len(unsolicited) != 1 || !bytes.Equal(unsolicited[0], wrong) {
		t.Fatalf("wrong unsolicited frames: %x", unsolicited)
	}
	if _, err = c.Exchange(context.Background(), request, ExchangeOptions{}); !errors.Is(err, io.EOF) {
		t.Fatalf("stale ACK accepted: %v", err)
	}
	if len(unsolicited) != 2 || !bytes.Equal(unsolicited[1], stale) {
		t.Fatalf("stale ACK wasn't surfaced: %x", unsolicited)
	}
}

func TestExchangeBulkCancelsBeforeFinalWrite(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tr := &testTransport{writeHook: cancel}
	c, err := NewClient(tr, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	request, _ := BuildFirmwareUpload([]byte("sample firmware"))
	if _, err = c.ExchangeBulk(ctx, request, 9, ExchangeOptions{}, nil); !errors.Is(err, context.Canceled) || !slices.Equal(tr.final, []bool{false}) {
		t.Fatalf("canceled job continued: %v %v", err, tr.final)
	}
}
