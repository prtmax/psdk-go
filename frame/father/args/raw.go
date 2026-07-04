package args

type RawMode int32

const (
	RawModeText   RawMode = 0
	RawModeBinary RawMode = 1
)

func (p RawMode) String() string {
	switch p {
	case RawModeText:
		return "TEXT"
	case RawModeBinary:
		return "BINARY"
	default:
		return "UNKNOWN"
	}
}

type Raw struct {
	Text    string
	Binary  []byte
	Newline bool
	Mode    RawMode
}

func RawText(text string, newline bool) *Raw {
	return &Raw{
		Text:    text,
		Newline: newline,
		Mode:    RawModeText,
	}
}

func RawBinary(binary []byte, newline bool) *Raw {
	return &Raw{
		Binary:  binary,
		Newline: newline,
		Mode:    RawModeBinary,
	}
}
