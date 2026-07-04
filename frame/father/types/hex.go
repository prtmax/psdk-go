package types

import (
	"encoding/hex"
)

type HexOutput struct {

	/**
	  Is format
	*/
	Format bool

	/**
	  Enable spacing between byte
	*/
	Spacing bool

	/**
	  Max length of line
	*/
	MaxLengthOfLine int
}

// DefOutput /**
func DefOutput() HexOutput {
	return HexOutput{
		Format:          true,
		Spacing:         true,
		MaxLengthOfLine: 64,
	}
}

// Output output
func (o HexOutput) Output(binary []byte) string {
	hexText := hex.EncodeToString(binary)
	if !o.Format {
		return hexText
	}

	ret := ""
	length := len(hexText)
	for i := 0; i < length; i++ {
		char := string([]rune(hexText)[i])
		ret += char
		x := i + 1
		if x%2 == 0 && o.Spacing {
			ret += " "
		}
		if x%(o.MaxLengthOfLine*2) == 0 {
			ret += "\n"
		}
	}
	return ret
}
