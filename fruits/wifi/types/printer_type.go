package types

// WIFIPrinter WiFi打印机类型枚举
type WIFIPrinter int

const (
	// Generic 通用WiFi打印机
	Generic WIFIPrinter = iota
)

// String 返回打印机类型字符串
func (p WIFIPrinter) String() string {
	switch p {
	case Generic:
		return "GENERIC"
	default:
		return "UNKNOWN"
	}
}
