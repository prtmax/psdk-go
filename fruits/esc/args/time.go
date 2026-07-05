package args

import (
	"encoding/binary"
	"time"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// ESetCurrentTime ESC设置当前时间参数
type ESetCurrentTime struct {
	BaseESCArg
	Time time.Time // 设置的时间
}

// NewESetCurrentTime 创建新的设置当前时间参数
func NewESetCurrentTime() *ESetCurrentTime {
	return &ESetCurrentTime{
		Time: time.Now(),
	}
}

// SetTime 设置时间
func (e *ESetCurrentTime) SetTime(t time.Time) *ESetCurrentTime {
	e.Time = t
	return e
}

// Header 获取命令头
func (e *ESetCurrentTime) Header() []byte {
	return []byte{0x10, 0xFF, 0xB0, 0x01, 0x01}
}

// Clause 生成命令子句
func (e *ESetCurrentTime) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, e.Header()...)

	// 时间格式：年(2字节) 月 日 时 分 秒
	year := e.Time.Year()
	yearBytes := make([]byte, 2)
	binary.LittleEndian.PutUint16(yearBytes, uint16(year))
	data = append(data, yearBytes...)
	data = append(data, byte(e.Time.Month()))
	data = append(data, byte(e.Time.Day()))
	data = append(data, byte(e.Time.Hour()))
	data = append(data, byte(e.Time.Minute()))
	data = append(data, byte(e.Time.Second()))

	return command.BinaryClause(data)
}

// ESetShutdownTime ESC设置关机时间参数
type ESetShutdownTime struct {
	BaseESCArg
	Minutes int // 关机延迟分钟数
}

// NewESetShutdownTime 创建新的设置关机时间参数
func NewESetShutdownTime() *ESetShutdownTime {
	return &ESetShutdownTime{
		Minutes: 0,
	}
}

// SetMinutes 设置关机延迟分钟数
func (e *ESetShutdownTime) SetMinutes(minutes int) *ESetShutdownTime {
	e.Minutes = minutes
	return e
}

// Header 获取命令头
func (e *ESetShutdownTime) Header() []byte {
	return []byte{0x10, 0xFF, 0x12}
}

// Clause 生成命令子句
func (e *ESetShutdownTime) Clause() *command.Clause {
	data := make([]byte, 0)
	data = append(data, e.Header()...)
	data = append(data, byte(e.Minutes))
	return command.BinaryClause(data)
}

// EGetShutdownTime ESC获取关机时间参数
type EGetShutdownTime struct {
	BaseESCArg
}

// NewEGetShutdownTime 创建新的获取关机时间参数
func NewEGetShutdownTime() *EGetShutdownTime {
	return &EGetShutdownTime{}
}

// Header 获取命令头
func (e *EGetShutdownTime) Header() []byte {
	return []byte{0x10, 0xFF, 0x13}
}

// Clause 生成命令子句
func (e *EGetShutdownTime) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}

// Newline 不需要换行
func (e *EGetShutdownTime) Newline() bool {
	return false
}

// EWakeup ESC唤醒参数
type EWakeup struct {
	BaseESCArg
}

// NewEWakeup 创建新的唤醒参数
func NewEWakeup() *EWakeup {
	return &EWakeup{}
}

// Header 获取命令头
func (e *EWakeup) Header() []byte {
	return []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
	}
}

// Clause 生成命令子句
func (e *EWakeup) Clause() *command.Clause {
	return command.BinaryClause(e.Header())
}
