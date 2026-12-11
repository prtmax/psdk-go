package pos

import (
	"encoding/binary"
	"errors"
	"math"
	"slices"

	"github.com/prtmax/psdk-go/fruits/pos/types"
	"github.com/prtmax/psdk-go/internal/thermalzlib"
)

type VendorCommand interface {
	AppendCommand(dst []byte) ([]byte, error)
}

// Vendor queues a binary command without adding line terminators.
func (b *BasicPOS) Vendor(cmd VendorCommand) error {
	p, err := cmd.AppendCommand(nil)
	if err == nil {
		b.commander.PushBinaryWithNewline(p, false)
	}
	return err
}

type VendorPage struct{ Width, Height uint16 }

func (p VendorPage) AppendCommand(dst []byte) ([]byte, error) {
	if p.Width == 0 || p.Height == 0 {
		return dst, errors.New("POS page dimensions are required")
	}
	return append(vendorCoordinates(append(dst, "\x1c\x4c\x70"...), p.Width, p.Height), 0), nil
}

type VendorPrint struct{ Horizontal, FeedToGap bool }

func (p VendorPrint) AppendCommand(dst []byte) ([]byte, error) {
	return append(dst, 0x1c, 0x4c, 0x6f, vendorBool(p.Horizontal), vendorBool(p.FeedToGap), 0, 0), nil
}

type VendorPageQR struct {
	X, Y     uint16
	Version  byte // Zero requests automatic selection.
	Level    types.Level
	Rotation types.Rotation
	Data     []byte // Text encoded in the printer's code page.
}

func (p VendorPageQR) AppendCommand(dst []byte) ([]byte, error) {
	if p.Version > 40 || p.Level < types.LevelL || p.Level > types.LevelH ||
		!validVendorRotation(p.Rotation) || len(p.Data) == 0 || len(p.Data) > math.MaxUint16 {
		return dst, errors.New("invalid POS vendor page QR parameters")
	}
	dst = slices.Grow(dst, 12+len(p.Data))
	dst = vendorCoordinates(append(dst, "\x1c\x4c\x42"...), p.X, p.Y)
	dst = append(dst, 2, byte(p.Rotation)<<6, byte(p.Level)<<6|p.Version)
	dst = binary.LittleEndian.AppendUint16(dst, uint16(len(p.Data)))
	return append(dst, p.Data...), nil
}

type VendorPageRaster struct {
	X, Y   uint16
	Width  uint16 // Pixels, not packed byte width.
	Height uint16
	Bitmap []byte // Uncompressed row-major bitmap, leftmost pixel in the high bit.
}

func (p VendorPageRaster) AppendCommand(dst []byte) ([]byte, error) {
	stride := (int(p.Width) + 7) / 8
	if stride == 0 || p.Height == 0 || len(p.Bitmap) != stride*int(p.Height) {
		return dst, errors.New("invalid POS vendor page bitmap dimensions or length")
	}
	dst = vendorCoordinates(append(dst, "\x1c\x4c\x6d"...), p.X, p.Y)
	dst = vendorCoordinates(dst, uint16(stride), p.Height)
	return thermalzlib.Append(append(dst, 0), p.Bitmap), nil
}

type VendorPageFont byte

const (
	VendorFont24 VendorPageFont = iota
	VendorFont16
	VendorFont32
	VendorFont24Double
	VendorFont32Double
	VendorFont24Triple
	VendorFont32Triple
)

type VendorTextStyle struct {
	Font                     VendorPageFont
	Rotation                 types.Rotation
	Bold, Underline, Reverse bool
}

// The Java enum is zero-based but its serializer switches on one-based
// values; map the font names to the flags documented in that switch.
var vendorFonts = [...]struct{ flags, scale byte }{
	{0x00, 0}, {0x10, 0}, {0x20, 0}, {0x00, 0x0a}, {0x20, 0x0a}, {0x00, 0x0f}, {0x20, 0x0f},
}

func (s VendorTextStyle) bytes() (flags, scale byte, err error) {
	if int(s.Font) >= len(vendorFonts) || !validVendorRotation(s.Rotation) {
		return 0, 0, errors.New("invalid POS vendor text font or rotation")
	}
	f := vendorFonts[s.Font]
	flags = f.flags | vendorBool(s.Bold)<<1 | vendorBool(s.Underline) | vendorBool(s.Reverse)<<2
	return flags, f.scale | byte(s.Rotation)<<6, nil
}

// VendorTextAt selects the text position and style. As in the Java API, it
// contains no text data. Queue encoded text separately to print it.
type VendorTextAt struct {
	X, Y uint16
	VendorTextStyle
}

func (t VendorTextAt) AppendCommand(dst []byte) ([]byte, error) {
	flags, scale, err := t.VendorTextStyle.bytes()
	if err != nil {
		return dst, err
	}
	return append(vendorCoordinates(append(dst, "\x1c\x4c\x74"...), t.X, t.Y), flags, scale), nil
}

type VendorTextRegion struct {
	VendorTextAt
	Width, Height uint16
}

func (t VendorTextRegion) AppendCommand(dst []byte) ([]byte, error) {
	flags, scale, err := t.VendorTextStyle.bytes()
	if err != nil {
		return dst, err
	}
	if t.Width == 0 || t.Height == 0 {
		return dst, errors.New("POS text region dimensions are required")
	}
	dst = vendorCoordinates(append(dst, "\x1c\x4c\x54"...), t.X, t.Y)
	return append(vendorCoordinates(dst, t.Width, t.Height), flags, scale), nil
}

type VendorLine struct {
	X1, Y1, X2, Y2 uint16
	Width          byte
}

func (l VendorLine) AppendCommand(dst []byte) ([]byte, error) {
	if l.Width == 0 {
		return dst, errors.New("POS line width is required")
	}
	dst = vendorCoordinates(append(dst, 0x1c, 0x4c, 0x6c, l.Width), l.X1, l.Y1)
	return vendorCoordinates(dst, l.X2, l.Y2), nil
}

type VendorReverseRegion struct {
	X1, Y1, X2, Y2 uint16
	Reverse        bool
}

func (r VendorReverseRegion) AppendCommand(dst []byte) ([]byte, error) {
	dst = vendorCoordinates(append(dst, "\x1c\x4c\x72"...), r.X1, r.Y1)
	return append(vendorCoordinates(dst, r.X2, r.Y2), 0, vendorBool(r.Reverse), 0), nil
}

type VendorPicture struct{ Index, Mode byte }

func (p VendorPicture) AppendCommand(dst []byte) ([]byte, error) {
	if p.Mode > 4 {
		return dst, errors.New("invalid POS flash picture mode")
	}
	return append(dst, 0x1c, 0x70, p.Index, p.Mode), nil
}

type VendorAlignment byte

const (
	VendorAlignLeft VendorAlignment = iota
	VendorAlignCenter
	VendorAlignRight
)

func (a VendorAlignment) AppendCommand(dst []byte) ([]byte, error) {
	if a > VendorAlignRight {
		return dst, errors.New("invalid POS alignment")
	}
	return append(dst, 0x1b, 0x61, byte(a)), nil
}

type VendorFontScale struct{ X, Y byte }

func (s VendorFontScale) AppendCommand(dst []byte) ([]byte, error) {
	if s.X == 0 || s.X > 8 || s.Y == 0 || s.Y > 8 {
		return dst, errors.New("POS font scale must be 1 to 8")
	}
	return append(dst, 0x1d, 0x21, (s.X-1)<<4|(s.Y-1)), nil
}

type VendorDoubleStrike bool

func (s VendorDoubleStrike) AppendCommand(dst []byte) ([]byte, error) {
	return append(dst, 0x1b, 0x47, vendorBool(bool(s))), nil
}

type VendorControl string

const (
	VendorFeedPage     VendorControl = "\x0c"
	VendorReturnLine   VendorControl = "\x0a\x0d"
	VendorBatteryQuery VendorControl = "\x10\xff\x50\xf1"
)

func (a VendorControl) AppendCommand(dst []byte) ([]byte, error) {
	switch a {
	case VendorFeedPage, VendorReturnLine, VendorBatteryQuery:
		return append(dst, a...), nil
	default:
		return dst, errors.New("unknown POS vendor control")
	}
}

func vendorCoordinates(dst []byte, x, y uint16) []byte {
	return binary.LittleEndian.AppendUint16(binary.LittleEndian.AppendUint16(dst, x), y)
}

func validVendorRotation(r types.Rotation) bool {
	return r >= types.Rotation0 && r <= types.Rotation270
}

func vendorBool(b bool) byte {
	if b {
		return 1
	}
	return 0
}
