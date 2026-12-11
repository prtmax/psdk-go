package command

import (
	"bytes"
	"container/list"

	"github.com/prtmax/psdk-go/frame/father/types"
)

type Command interface {

	/*
	   Binary command
	*/
	Binary() []byte

	/*
	   String command
	*/
	String() string

	/*
	   Hex binary command
	*/
	Hex() string

	/*
	   Hex binary command with option
	*/
	HexWithOption(option types.HexOutput) string
}

type _DefaultCommand struct {
	clauses              *list.List
	omitTrailingNewlines bool
}

func DefaultCommand(clauses *list.List) *_DefaultCommand {
	return &_DefaultCommand{clauses: clauses}
}

func (receiver _DefaultCommand) Binary() []byte {
	var stop *list.Element
	if receiver.omitTrailingNewlines {
		for e := receiver.clauses.Back(); e != nil && e.Value.(*Clause).type_ == ClauseTypeNewline; e = e.Prev() {
			stop = e
		}
	}
	buffer := bytes.NewBuffer([]byte{})

	for i := receiver.clauses.Front(); i != stop; i = i.Next() {
		clause := i.Value.(*Clause)
		switch clause.type_ {
		case ClauseTypeText:
			buffer.WriteString(clause.text)
		case ClauseTypeBinary, ClauseTypeNewline:
			buffer.Write(clause.binary)
		}
	}
	return buffer.Bytes()
}

func (receiver _DefaultCommand) String() string {
	binary := receiver.Binary()
	return bytes.NewBuffer(binary).String()
}

func (receiver _DefaultCommand) Hex() string {
	option := types.DefOutput()
	return receiver.HexWithOption(option)
}

func (receiver _DefaultCommand) HexWithOption(option types.HexOutput) string {
	binary := receiver.Binary()
	return option.Output(binary)
}
