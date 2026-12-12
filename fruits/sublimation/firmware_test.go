package sublimation

import (
	"bytes"
	"context"
	"testing"

	"github.com/prtmax/psdk-go/algorithms/colorcore"
)

func (s *jobScript) bulk(p []byte, size int) {
	ack := frame(Opcode(p[:4]), 0)
	for len(p) > size {
		s.steps = append(s.steps, jobStep{write: p[:size]})
		p = p[size:]
	}
	s.steps = append(s.steps, jobStep{write: p, reply: ack})
}

func TestUploadFirmware(t *testing.T) {
	raw := []byte("D-380 firmware payload")
	t.Run("raw", func(t *testing.T) {
		s := jobScript{t: t}
		p, err := BuildFirmwareUpload(raw)
		if err != nil {
			t.Fatal(err)
		}
		const size = 8
		s.bulk(p, size)
		result, err := s.client().UploadFirmware(context.Background(), raw, FirmwareOptions{ChunkSize: size}, nil)
		if err != nil || result.ChunksAcknowledged != (len(p)+size-1)/size || result.BytesAcknowledged != len(p) {
			t.Fatalf("result = %+v, %v", result, err)
		}
	})
	t.Run("LZO", func(t *testing.T) {
		s := jobScript{t: t}
		const size = 8
		var sent int
		var last []byte
		for i := range 3 {
			block := raw[i*size : min((i+1)*size, len(raw))]
			p, err := BuildFirmwareLZOChunk(uint16(i), 3, uint32(len(block)), colorcore.AppendLZO1X(nil, block))
			if err != nil {
				t.Fatal(err)
			}
			s.bulk(p, size)
			sent += len(p)
			last = s.steps[len(s.steps)-1].reply
		}
		var count int
		result, err := s.client().UploadFirmware(context.Background(), raw, FirmwareOptions{Mode: FirmwareLZO, ChunkSize: size}, func(n, total int) {
			count++
			if n != min(count*size, len(raw)) || total != len(raw) {
				t.Errorf("invalid progress %d/%d in call %d", n, total, count)
			}
		})
		if err != nil || count != 3 || result.ChunksAcknowledged != 3 || result.BytesAcknowledged != sent || !bytes.Equal(result.LastReply, last) {
			t.Fatalf("result = %+v, %v, progress calls = %d", result, err, count)
		}
	})
	t.Run("lost block ACK", func(t *testing.T) {
		c, err := NewClient(&testTransport{}, 0, nil)
		if err != nil {
			t.Fatal(err)
		}
		transport := c.transport.(*testTransport)
		result, err := c.UploadFirmware(context.Background(), raw, FirmwareOptions{Mode: FirmwareLZO, ChunkSize: 8}, nil)
		combined := bytes.Join(transport.written, nil)
		first, _ := AppendCompressedFirmwareChunk(nil, 0, 3, raw[:8])
		if err == nil || result.ChunksAcknowledged != 0 || !bytes.Equal(combined, first) {
			t.Fatalf("result = %+v, err = %v, wrote %x, want only %x", result, err, combined, first)
		}
	})
	t.Run("bad magic", func(t *testing.T) {
		s := jobScript{t: t}
		if _, err := s.client().UploadFirmware(context.Background(), []byte("not firmware"), FirmwareOptions{}, nil); err == nil {
			t.Fatal("accepted invalid firmware magic")
		}
	})
}
