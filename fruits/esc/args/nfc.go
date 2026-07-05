package args

import (
	"github.com/prtmax/psdk-go/frame/father/command"
)

// ENfcUID ESC NFC UID查询参数
type ENfcUID struct {
	BaseESCArg
}

// NewENfcUID 创建新的NFC UID查询参数
func NewENfcUID() *ENfcUID {
	return &ENfcUID{}
}

// Header 获取命令头
func (e *ENfcUID) Header() []byte {
	return []byte{0x10, 0xFF, 0x35, 0x21}
}

// Clause 生成命令子句
func (e *ENfcUID) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *ENfcUID) Newline() bool {
	return false
}

// ENfcPaper ESC NFC纸张查询参数
type ENfcPaper struct {
	BaseESCArg
}

// NewENfcPaper 创建新的NFC纸张查询参数
func NewENfcPaper() *ENfcPaper {
	return &ENfcPaper{}
}

// Header 获取命令头
func (e *ENfcPaper) Header() []byte {
	return []byte{0x10, 0xFF, 0x35, 0x12}
}

// Clause 生成命令子句
func (e *ENfcPaper) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *ENfcPaper) Newline() bool {
	return false
}

// ENfcUsedLength ESC NFC已用长度查询参数
type ENfcUsedLength struct {
	BaseESCArg
}

// NewENfcUsedLength 创建新的NFC已用长度查询参数
func NewENfcUsedLength() *ENfcUsedLength {
	return &ENfcUsedLength{}
}

// Header 获取命令头
func (e *ENfcUsedLength) Header() []byte {
	return []byte{0x10, 0xFF, 0x35, 0x22}
}

// Clause 生成命令子句
func (e *ENfcUsedLength) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *ENfcUsedLength) Newline() bool {
	return false
}

// ENfcRestLength ESC NFC剩余长度查询参数
type ENfcRestLength struct {
	BaseESCArg
}

// NewENfcRestLength 创建新的NFC剩余长度查询参数
func NewENfcRestLength() *ENfcRestLength {
	return &ENfcRestLength{}
}

// Header 获取命令头
func (e *ENfcRestLength) Header() []byte {
	return []byte{0x10, 0xFF, 0x35, 0x23}
}

// Clause 生成命令子句
func (e *ENfcRestLength) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *ENfcRestLength) Newline() bool {
	return false
}
