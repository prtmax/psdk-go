package sublimation

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"time"
)

type FirmwareMode byte

const (
	FirmwareRaw FirmwareMode = iota
	FirmwareLZO
)

type FirmwareOptions struct {
	Mode        FirmwareMode
	MagicPrefix string        // Empty requires the standard D-380 header.
	ChunkSize   int           // Zero uses MaxBulkChunkSize.
	Timeout     time.Duration // Zero uses 60 seconds per exchange.
}

type FirmwareResult struct {
	ChunksAcknowledged int // Raw transport chunks or compressed firmware blocks.
	BytesAcknowledged  int // Bytes on the wire, including command headers.
	LastReply          []byte
}

// UploadFirmware serializes the entire update on the connection. onProgress
// reports raw firmware bytes acknowledged; it must not reenter the client.
// Neither failed nor partially written commands are automatically retried.
func (c *Client) UploadFirmware(ctx context.Context, data []byte, opts FirmwareOptions, onProgress func(acknowledged, total int)) (FirmwareResult, error) {
	var result FirmwareResult
	if opts.ChunkSize == 0 {
		opts.ChunkSize = MaxBulkChunkSize
	}
	if opts.MagicPrefix == "" {
		opts.MagicPrefix = "D-380"
	}
	if opts.Mode > FirmwareLZO || opts.ChunkSize < 1 || opts.ChunkSize > MaxBulkChunkSize || opts.Timeout < 0 {
		return result, errors.New("invalid sublimation firmware upload options")
	}
	if !validFirmwareSize(data) || !bytes.HasPrefix(data, []byte(opts.MagicPrefix)) {
		return result, fmt.Errorf("invalid sublimation firmware size or missing magic %q", opts.MagicPrefix)
	}
	if err := c.acquire(ctx); err != nil {
		return result, err
	}
	defer c.release()
	exchange := ExchangeOptions{Timeout: durationOr(opts.Timeout, time.Minute)}
	if opts.Mode == FirmwareRaw {
		p, _ := BuildFirmwareUpload(data)
		reply, err := c.exchangeLocked(ctx, p, opts.ChunkSize, exchange, nil)
		if err != nil {
			return result, err
		}
		if onProgress != nil {
			onProgress(len(data), len(data))
		}
		return FirmwareResult{1 + (len(p)-1)/opts.ChunkSize, len(p), reply}, nil
	}

	total := 1 + (len(data)-1)/opts.ChunkSize
	if total > math.MaxUint16 {
		return result, errors.New("sublimation firmware exceeds LZO chunk count")
	}
	var buf []byte
	for i := range total {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		start := i * opts.ChunkSize
		end := start + min(opts.ChunkSize, len(data)-start)
		buf, _ = AppendCompressedFirmwareChunk(buf[:0], uint16(i), uint16(total), data[start:end])
		reply, err := c.exchangeLocked(ctx, buf, opts.ChunkSize, exchange, nil)
		if err != nil {
			return result, fmt.Errorf("send sublimation firmware block %d of %d: %w", i+1, total, err)
		}
		result.ChunksAcknowledged++
		result.BytesAcknowledged += len(buf)
		result.LastReply = reply
		if onProgress != nil {
			onProgress(end, len(data))
		}
	}
	return result, nil
}
