package emapi

import (
	"context"
	"encoding/binary"
	"fmt"
	"slices"
)

// AppendFileChunk writes the 1-based sequence number and payload to dst.
func AppendFileChunk(dst []byte, index uint16, data []byte) ([]byte, error) {
	if index == 0 {
		return dst, fmt.Errorf("invalid EMAPI file chunk index: 0")
	}
	if len(data) > MaxPayloadLength-FileChunkHeaderLength {
		return dst, fmt.Errorf("%w: file chunk has %d data bytes", ErrPayloadLength, len(data))
	}
	dst = slices.Grow(dst, FileChunkHeaderLength+len(data))
	dst = binary.LittleEndian.AppendUint16(dst, index)
	dst = binary.LittleEndian.AppendUint16(dst, uint16(len(data)))
	return append(dst, data...), nil
}

func (p *Printer) startFile(ctx context.Context, parent, child byte, fileType uint16, size uint32) error {
	payload, err := AppendTLV(nil, TLVUint16(0x01, fileType), TLVUint32(0x02, size))
	if err != nil {
		return err
	}
	return p.sendACK(ctx, parent, child, payload)
}

func (p *Printer) transferFileChunk(ctx context.Context, parent, child byte, index uint16, data []byte) error {
	if index == 0 {
		return fmt.Errorf("invalid EMAPI file chunk index: 0")
	}
	if err := p.acquire(ctx); err != nil {
		return err
	}
	defer p.release()
	mtu, err := p.mtuLocked(ctx)
	if err != nil {
		return err
	}
	capacity, err := FilePayloadCapacity(mtu)
	if err != nil {
		return err
	}
	if len(data) > capacity {
		return fmt.Errorf("%w: file chunk has %d bytes, MTU %d allows %d", ErrPayloadLength, len(data), mtu, capacity)
	}
	payload, err := AppendFileChunk(nil, index, data)
	if err != nil {
		return err
	}
	cmd := request(parent, child, payload)
	_, err = p.send(ctx, cmd, matchResponse(cmd, true), p.Session.opts.MaxRetries)
	return err
}

func (p *Printer) StartMainControllerOTA(ctx context.Context, fileType uint16, totalSize uint32) error {
	return p.startFile(ctx, ParentFile, ChildFileStart, fileType, totalSize)
}

func (p *Printer) TransferMainControllerOTAChunk(ctx context.Context, index uint16, data []byte) error {
	return p.transferFileChunk(ctx, ParentFile, ChildFileTransfer, index, data)
}

func (p *Printer) FinishMainControllerOTA(ctx context.Context) error {
	return p.sendACK(ctx, ParentFile, ChildFileEnd, nil)
}

func (p *Printer) UpgradeMainController(ctx context.Context) error {
	return p.sendACK(ctx, ParentFile, ChildFileUpgrade, nil)
}

func (p *Printer) StartWiFiFileDownload(ctx context.Context, fileType uint16, totalSize uint32) error {
	return p.startFile(ctx, ParentWiFi, ChildWiFiFileStart, fileType, totalSize)
}

func (p *Printer) TransferWiFiFileDownloadChunk(ctx context.Context, index uint16, data []byte) error {
	return p.transferFileChunk(ctx, ParentWiFi, ChildWiFiFileTransfer, index, data)
}

func (p *Printer) FinishWiFiFileDownload(ctx context.Context) error {
	return p.sendACK(ctx, ParentWiFi, ChildWiFiFileEnd, nil)
}
