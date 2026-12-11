package pos

import (
	"encoding/binary"
	"errors"
	"math"

	"github.com/prtmax/psdk-go/fruits/pos/types"
)

// PagePDF417 is the vendor's positioned PDF417 command (FS L B), not a
// reference to a PDF document. Data is supplied in the printer's code page.
type PagePDF417 struct {
	X, Y     uint16
	Width    byte
	Rotation types.Rotation
	Data     []byte
}

func (p PagePDF417) AppendCommand(dst []byte) ([]byte, error) {
	if p.Rotation < types.Rotation0 || p.Rotation > types.Rotation270 || p.Width == 0 || len(p.Data) == 0 || len(p.Data) > math.MaxUint16 {
		return dst, errors.New("invalid POS page PDF417 parameters")
	}
	dst = append(dst, 0x1c, 0x4c, 0x42)
	dst = binary.LittleEndian.AppendUint16(dst, p.X)
	dst = binary.LittleEndian.AppendUint16(dst, p.Y)
	dst = append(dst, 0, byte(p.Rotation)<<6, p.Width)
	dst = binary.LittleEndian.AppendUint16(dst, uint16(len(p.Data)))
	return append(dst, p.Data...), nil
}

func (b *BasicPOS) PDF417(p PagePDF417) error {
	wire, err := p.AppendCommand(nil)
	if err != nil {
		return err
	}
	b.commander.PushBinaryWithNewline(wire, false)
	return nil
}
