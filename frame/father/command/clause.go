package command

import "github.com/prtmax/psdk-go/frame/father/types"

type ClauseType int32

const (
	ClauseTypeText    ClauseType = 0
	ClauseTypeBinary  ClauseType = 1
	ClauseTypeNewline ClauseType = 2
)

func (p ClauseType) String() string {
	switch p {
	case ClauseTypeText:
		return "TEXT"
	case ClauseTypeBinary:
		return "BINARY"
	case ClauseTypeNewline:
		return "NEWLINE"
	default:
		return "UNKNOWN"
	}
}

// Clause Command clause/**
type Clause struct {
	type_  ClauseType // command type
	binary []byte     // binary command
	text   string     // text command
}

func TextClause(text string) *Clause {
	return &Clause{
		text:  text,
		type_: ClauseTypeText,
	}
}

func BinaryClause(binary []byte) *Clause {
	return &Clause{
		binary: binary,
		type_:  ClauseTypeBinary,
	}
}

func NewlineClause() *Clause {
	return &Clause{
		binary: []byte(types.CRLF),
		type_:  ClauseTypeNewline,
	}
}

// AppendTo appends the wire bytes of the clause without converting binary to text.
func (c *Clause) AppendTo(dst []byte) []byte {
	if c.type_ == ClauseTypeText {
		return append(dst, c.text...)
	}
	return append(dst, c.binary...)
}

// String 返回clause的字符串表示
func (c *Clause) String() string {
	switch c.type_ {
	case ClauseTypeText:
		return c.text
	case ClauseTypeBinary:
		return string(c.binary)
	case ClauseTypeNewline:
		return string(c.binary)
	default:
		return ""
	}
}
