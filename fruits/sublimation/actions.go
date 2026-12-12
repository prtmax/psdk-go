package sublimation

import (
	"encoding/binary"
	"errors"
	"math"

	"github.com/prtmax/psdk-go/algorithms/colorcore"
)

func BuildInjectCard() []byte { return frame("\x1bP\x00\x00", 8) }
func BuildEjectCard(hold bool) []byte {
	out := frame("\x1bE\x00\x00", 8)
	if hold {
		out[8] = 'E'
	}
	return out
}
func BuildFlipCard() []byte { return frame("\x1bR\x00\x00", 8) }

func BuildMoveCardTo(external, clip, action byte) ([]byte, error) {
	if external > 15 || clip > 15 {
		return nil, errors.New("card position must fit in four bits")
	}
	out := frame("\x1c\xaa\x80\x00", 16)
	copy(out[8:22], "RFID Find Card")
	out[22], out[23] = external|clip<<4, action
	return out, nil
}

func BuildMoveCardBack(position byte, force, flip bool, action byte) []byte {
	out := frame("\x1c\xaa\x82\x00", 16)
	copy(out[8:22], "RFID Find Stop")
	out[22], out[23] = wireBool(position != 0 || force || flip), action
	return out
}

func BuildRecycleCard(fromClip bool) []byte {
	out := frame("\x1c\xaa\x8f\x00", 16)
	// Vendor firmware expects a 24-byte write with an eight-byte declared body.
	binary.LittleEndian.PutUint32(out[4:], 8)
	out[8], out[9] = 2, wireBool(fromClip)
	return out
}

func BuildInitializePrinter() []byte { return frame("\x1bI\x00\x00", 8) }
func BuildClearPrinterCache() []byte { return frame("\x1c\xaa\x89\x00", 16) }
func BuildPrintSelfTestCard() []byte { return []byte("\x1f\x54\x04\x00") }
func BuildPrintTestCard() []byte {
	out := frame("\x1c\x77\x54\x00", 8)
	copy(out[8:], "TESTP")
	return out
}

func BuildFirmwareUpload(data []byte) ([]byte, error) {
	if !validFirmwareSize(data) {
		return nil, errors.New("invalid FWUP data size")
	}
	out := frame("\x1c\x77\x46\x00", 16+len(data))
	copy(out[8:], "FWUP")
	copy(out[24:], data)
	return out, nil
}

func validFirmwareSize(data []byte) bool {
	return len(data) > 0 && len(data) <= math.MaxInt-24 && uint64(len(data)) <= math.MaxUint32-16
}

// BuildFirmwareLZOChunk frames an already compressed chunk, with a zero-based index.
func BuildFirmwareLZOChunk(index, total uint16, rawSize uint32, compressed []byte) ([]byte, error) {
	if !validFirmwareSize(compressed) || total == 0 || index >= total || rawSize == 0 {
		return nil, errors.New("invalid FWLZ chunk")
	}
	out := frame("\x1c\x77\x46\x01", 16+len(compressed))
	copy(out[8:], "FWLZ")
	put := binary.LittleEndian
	put.PutUint16(out[12:], index)
	put.PutUint16(out[14:], total)
	put.PutUint32(out[16:], rawSize)
	put.PutUint32(out[20:], uint32(len(compressed)))
	copy(out[24:], compressed)
	return out, nil
}

// AppendCompressedFirmwareChunk compresses and frames one raw FWLZ block.
// Callers may reuse dst for the next block after the previous ACK.
func AppendCompressedFirmwareChunk(dst []byte, index, total uint16, data []byte) ([]byte, error) {
	if len(data) == 0 || len(data) > MaxBulkChunkSize || total == 0 || index >= total {
		return dst, errors.New("invalid uncompressed FWLZ chunk")
	}
	start := len(dst)
	var header [24]byte
	copy(header[:], "\x1c\x77\x46\x01")
	copy(header[8:], "FWLZ")
	put := binary.LittleEndian
	put.PutUint16(header[12:], index)
	put.PutUint16(header[14:], total)
	put.PutUint32(header[16:], uint32(len(data)))
	out := colorcore.AppendLZO1X(append(dst, header[:]...), data)
	size := uint32(len(out) - start - len(header))
	put.PutUint32(out[start+4:], 16+size)
	put.PutUint32(out[start+20:], size)
	return out, nil
}
