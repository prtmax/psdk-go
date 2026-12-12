package types

// CodeType retains compatibility with APIs accepting arbitrary TSPL type names.
type CodeType = string

const (
	CODE128 CodeType = "128"
	CODE39  CodeType = "39"
	CODE93  CodeType = "93"
	ITF     CodeType = "ITF"
	UPCA    CodeType = "UPCA"
	UPCE    CodeType = "UPCE"
	CODABAR CodeType = "CODABAR"
	EAN8    CodeType = "EAN8"
	EAN13   CodeType = "EAN13"
)
