package args

import (
	"github.com/prtmax/psdk-go/frame/father/command"
)

// CStatus CPCL状态查询参数
type CStatus struct {
	BaseCPCLArg
}

// NewCStatus 创建新的状态查询参数
func NewCStatus() *CStatus {
	return &CStatus{}
}

// Header 获取命令头 (二进制数据)
func (c *CStatus) Header() string {
	return ""
}

// Clause 生成命令子句
func (c *CStatus) Clause() *command.Clause {
	// 状态查询使用特定的二进制数据
	data := []byte{0x10, 0x04, 0x05}
	return command.BinaryClause(data)
}

// Newline 状态查询不需要换行
func (c *CStatus) Newline() bool {
	return false
}

// CSN CPCL序列号查询参数
type CSN struct {
	BaseCPCLArg
}

// NewCSN 创建新的序列号查询参数
func NewCSN() *CSN {
	return &CSN{}
}

// Header 获取命令头
func (c *CSN) Header() string {
	return ""
}

// Clause 生成命令子句
func (c *CSN) Clause() *command.Clause {
	// 序列号查询使用特定的二进制数据
	data := []byte{0x10, 0xff, 0xef, 0xf2}
	return command.BinaryClause(data)
}

// CVersion CPCL版本查询参数
type CVersion struct {
	BaseCPCLArg
}

// NewCVersion 创建新的版本查询参数
func NewCVersion() *CVersion {
	return &CVersion{}
}

// Header 获取命令头
func (c *CVersion) Header() string {
	return ""
}

// Clause 生成命令子句
func (c *CVersion) Clause() *command.Clause {
	// 版本查询使用特定的二进制数据
	data := []byte{0x10, 0xff, 0xef, 0xf1}
	return command.BinaryClause(data)
}

// CBatteryVolume CPCL电池电量查询参数
type CBatteryVolume struct {
	BaseCPCLArg
}

// NewCBatteryVolume 创建新的电池电量查询参数
func NewCBatteryVolume() *CBatteryVolume {
	return &CBatteryVolume{}
}

// Header 获取命令头
func (c *CBatteryVolume) Header() string {
	return ""
}

// Clause 生成命令子句
func (c *CBatteryVolume) Clause() *command.Clause {
	// 电池电量查询使用特定的二进制数据
	data := []byte{0x10, 0xff, 0xef, 0xf3}
	return command.BinaryClause(data)
}

// CModel CPCL型号查询参数
type CModel struct {
	BaseCPCLArg
}

// NewCModel 创建新的型号查询参数
func NewCModel() *CModel {
	return &CModel{}
}

// Header 获取命令头
func (c *CModel) Header() string {
	return ""
}

// Clause 生成命令子句
func (c *CModel) Clause() *command.Clause {
	// 型号查询使用特定的二进制数据
	data := []byte{0x10, 0xff, 0xef, 0xf0}
	return command.BinaryClause(data)
}
