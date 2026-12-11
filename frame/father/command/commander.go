package command

import (
	"container/list"
	"strconv"
	"strings"

	"github.com/prtmax/psdk-go/frame/father/args"
	"github.com/prtmax/psdk-go/frame/father/types"
	"github.com/prtmax/psdk-go/frame/toolkit/variable"
)

// Commander Command builder
type Commander struct {
	variable          map[string]string // variable
	clauses           *list.List        // clauses
	enableAutoNewLine bool              // is enabled auto new line
}

func Make() *Commander {
	return MakeCommander()
}

func MakeCommander() *Commander {
	return MakeCommanderWithNewline(true)
}

func MakeCommanderWithNewline(enableAutoNewLine bool) *Commander {
	return &Commander{
		variable:          make(map[string]string),
		clauses:           list.New(),
		enableAutoNewLine: enableAutoNewLine,
	}
}

func (c *Commander) PushText(command string) *Commander {
	return c.PushTextWithNewLine(command, true)
}

func (c *Commander) PushTextWithNewLine(command string, newline bool) *Commander {
	if strings.HasPrefix(command, types.CRLF) {
		command = command[2:]
	}
	c.clauses.PushBack(TextClause(command))
	if c.enableAutoNewLine {
		if !newline {
			return c
		}
		c.Newline()
	} else {
		if newline {
			c.Newline()
		}
	}
	return c
}

func (c *Commander) PushBinary(binary []byte) *Commander {
	return c.PushBinaryWithNewline(binary, true)
}

func (c *Commander) PushBinaryWithNewline(binary []byte, newline bool) *Commander {
	c.clauses.PushBack(BinaryClause(binary))
	if c.enableAutoNewLine {
		if !newline {
			return c
		}
		c.Newline()
	} else {
		if newline {
			c.Newline()
		}
	}
	return c
}

// PushClause adds a clause as-is without synthesizing a line terminator.
func (c *Commander) PushClause(clause *Clause) *Commander {
	c.clauses.PushBack(clause)
	return c
}

func (c *Commander) PushRaw(raw *args.Raw) *Commander {
	switch raw.Mode {
	case args.RawModeText:
		return c.PushTextWithNewLine(raw.Text, raw.Newline)
	case args.RawModeBinary:
		return c.PushBinaryWithNewline(raw.Binary, raw.Newline)
	}
	return c
}

func (c *Commander) Newline() *Commander {
	c.clauses.PushBack(NewlineClause())
	return c
}

func (c *Commander) Variable(name string, value string) *Commander {
	c.variable[name] = value
	return c
}

func (c *Commander) Clear() *Commander {
	c.clauses.Init()
	c.variable = make(map[string]string)
	return c
}

func (c *Commander) Command() Command {
	return DefaultCommand(c.clauses)
}

// CommandWithoutTrailingNewlines omits only newline clauses, not bytes inside
// a length-prefixed or raw command.
func (c *Commander) CommandWithoutTrailingNewlines() Command {
	return &_DefaultCommand{clauses: c.clauses, omitTrailingNewlines: true}
}

func (c Commander) String() string {
	text := ""
	var next *list.Element
	for e := c.clauses.Front(); e != nil; e = next {
		next = e.Next()
		clause := e.Value.(*Clause)
		switch clause.type_ {
		case ClauseTypeText:
			text += variable.ReplaceVariable(clause.text, c.variable)
			continue
		case ClauseTypeBinary:
			lenx := len(clause.binary)
			text += "<BINARY>(" + strconv.Itoa(lenx) + ")"
			continue
		case ClauseTypeNewline:
			text += "\\r\\n" + types.LF
			continue
		}
	}
	return text
}
