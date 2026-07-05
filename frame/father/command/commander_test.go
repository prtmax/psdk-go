package command

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"github.com/prtmax/psdk-go/frame/father/args"
	"github.com/prtmax/psdk-go/frame/father/types"
	"testing"
)

func TestCommander(t *testing.T) {
	commander := MakeCommander()
	commander.PushText("PAPER 10 20")
	commander.PushRaw(args.RawText("SIZE 12", false))
	command := commander.Command()

	fmt.Println("TEXT COMMAND")
	fmt.Println(command.String())

	fmt.Println("BINARY COMMAND")
	fmt.Println(command.Binary())

	fmt.Println("HEX COMMAND")
	fmt.Println(command.HexWithOption(types.HexOutput{
		Format:          true,
		Spacing:         true,
		MaxLengthOfLine: 4,
	}))

	hexText := command.HexWithOption(types.HexOutput{Format: false})
	recoveryBytes, _ := hex.DecodeString(hexText)
	fmt.Println("RECOVERY HEX")
	fmt.Println(recoveryBytes)

	fmt.Println("RECOVERY STRING")
	fmt.Println(bytes.NewBuffer(recoveryBytes).String())
}
