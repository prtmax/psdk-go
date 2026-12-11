package emapi

import (
	"fmt"
	"slices"
)

const (
	FileChunkHeaderLength = 4
	FileChunkAlignment    = 32
)

func PrintPayloadCapacity(maxPacketLength int) (int, error) {
	if maxPacketLength <= MinFrameLength {
		return 0, fmt.Errorf("EMAPI print packet of %d bytes cannot hold any data", maxPacketLength)
	}
	return min(maxPacketLength-MinFrameLength, MaxPayloadLength), nil
}

func FilePayloadCapacity(mtu int) (int, error) {
	overhead := MinFrameLength + FileChunkHeaderLength
	if mtu < overhead+FileChunkAlignment {
		return 0, fmt.Errorf("EMAPI file packet of %d bytes cannot hold one aligned block", mtu)
	}
	capacity := min(mtu-overhead, MaxPayloadLength-FileChunkHeaderLength)
	return capacity / FileChunkAlignment * FileChunkAlignment, nil
}

// WalkPrintChunks calls send for each payload in order, with no data copy.
// The callback must not mutate the view. It can retain it while data stays valid.
func WalkPrintChunks(data []byte, maxPacketLength int, send func([]byte) error) error {
	size, err := PrintPayloadCapacity(maxPacketLength)
	if err != nil {
		return err
	}
	for len(data) > 0 {
		n := min(size, len(data))
		if err := send(data[:n:n]); err != nil {
			return err
		}
		data = data[n:]
	}
	return nil
}

// ChunkPrintData returns independent payloads for callers that queue the chunks.
func ChunkPrintData(data []byte, maxPacketLength int) ([][]byte, error) {
	var chunks [][]byte
	err := WalkPrintChunks(data, maxPacketLength, func(chunk []byte) error {
		chunks = append(chunks, slices.Clone(chunk))
		return nil
	})
	return chunks, err
}
