package args

import (
	"time"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// ESetCurrentTime ESC设置当前时间参数
type ESetCurrentTime struct {
	BaseESCArg
	Time          time.Time // 设置的时间
	clock         ClockFields
	explicitClock bool
}

// ClockFields are the seven one-byte values used by the vendor RTC command.
type ClockFields struct {
	Second, Minute, Hour, Day, Week, Month, Year byte
}

func (c ClockFields) AppendTo(dst []byte) []byte {
	return append(dst, 0x10, 0xff, 0x14, 0x02, c.Second, c.Minute, c.Hour, c.Day, c.Week, c.Month, c.Year)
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
	e.explicitClock = false
	return e
}

// SetClockFields selects explicit device values, including its weekday and year conventions.
func (e *ESetCurrentTime) SetClockFields(c ClockFields) *ESetCurrentTime {
	e.clock, e.explicitClock = c, true
	return e
}

// Header 获取命令头
func (e *ESetCurrentTime) Header() []byte {
	return []byte{0x10, 0xff, 0x14, 0x02}
}

// Clause 生成命令子句
func (e *ESetCurrentTime) Clause() *command.Clause {
	if e.explicitClock {
		return command.BinaryClause(e.clock.AppendTo(nil))
	}
	t := e.Time
	// Use Sunday=0 and the calendar year within the century.
	c := ClockFields{byte(t.Second()), byte(t.Minute()), byte(t.Hour()), byte(t.Day()),
		byte(t.Weekday()), byte(t.Month()), byte(t.Year() % 100)}
	return command.BinaryClause(c.AppendTo(nil))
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
	return command.BinaryClause([]byte{0x10, 0xff, 0x12, byte(e.Minutes / 256), byte(e.Minutes % 256)})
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
