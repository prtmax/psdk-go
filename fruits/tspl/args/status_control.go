package args

import (
	"github.com/prtmax/psdk-go/frame/father/command"
)

// TStatus TSPL状态查询参数
type TStatus struct {
	BaseTSPLArg
}

// NewTStatus 创建新的状态查询参数
func NewTStatus() *TStatus {
	return &TStatus{}
}

// Header 获取命令头
func (t *TStatus) Header() string {
	return "~!T"
}

// Clause 生成命令子句
func (t *TStatus) Clause() *command.Clause {
	return command.TextClause(t.Header())
}

// TSN TSPL序列号查询参数
type TSN struct {
	BaseTSPLArg
}

// NewTSN 创建新的序列号查询参数
func NewTSN() *TSN {
	return &TSN{}
}

// Header 获取命令头
func (t *TSN) Header() string {
	return "~!SN"
}

// Clause 生成命令子句
func (t *TSN) Clause() *command.Clause {
	return command.TextClause(t.Header())
}

// TSNs TSPL多序列号查询参数
type TSNs struct {
	BaseTSPLArg
}

// NewTSNs 创建新的多序列号查询参数
func NewTSNs() *TSNs {
	return &TSNs{}
}

// Header 获取命令头
func (t *TSNs) Header() string {
	return "~!SNS"
}

// Clause 生成命令子句
func (t *TSNs) Clause() *command.Clause {
	return command.TextClause(t.Header())
}

// TVersion TSPL版本查询参数
type TVersion struct {
	BaseTSPLArg
}

// NewTVersion 创建新的版本查询参数
func NewTVersion() *TVersion {
	return &TVersion{}
}

// Header 获取命令头
func (t *TVersion) Header() string {
	return "~!@"
}

// Clause 生成命令子句
func (t *TVersion) Clause() *command.Clause {
	return command.TextClause(t.Header())
}

// TVersions TSPL多版本查询参数
type TVersions struct {
	BaseTSPLArg
}

// NewTVersions 创建新的多版本查询参数
func NewTVersions() *TVersions {
	return &TVersions{}
}

// Header 获取命令头
func (t *TVersions) Header() string {
	return "~!@@"
}

// Clause 生成命令子句
func (t *TVersions) Clause() *command.Clause {
	return command.TextClause(t.Header())
}

// TModels TSPL型号查询参数
type TModels struct {
	BaseTSPLArg
}

// NewTModels 创建新的型号查询参数
func NewTModels() *TModels {
	return &TModels{}
}

// Header 获取命令头
func (t *TModels) Header() string {
	return "~!I"
}

// Clause 生成命令子句
func (t *TModels) Clause() *command.Clause {
	return command.TextClause(t.Header())
}

// TBatteryVolume TSPL电池电量查询参数
type TBatteryVolume struct {
	BaseTSPLArg
}

// NewTBatteryVolume 创建新的电池电量查询参数
func NewTBatteryVolume() *TBatteryVolume {
	return &TBatteryVolume{}
}

// Header 获取命令头
func (t *TBatteryVolume) Header() string {
	return "~!B"
}

// Clause 生成命令子句
func (t *TBatteryVolume) Clause() *command.Clause {
	return command.TextClause(t.Header())
}

// TReadState TSPL读取状态参数
type TReadState struct {
	BaseTSPLArg
}

// NewTReadState 创建新的读取状态参数
func NewTReadState() *TReadState {
	return &TReadState{}
}

// Header 获取命令头
func (t *TReadState) Header() string {
	return "~!?"
}

// Clause 生成命令子句
func (t *TReadState) Clause() *command.Clause {
	return command.TextClause(t.Header())
}

// TSelfTest TSPL自检参数
type TSelfTest struct {
	BaseTSPLArg
}

// NewTSelfTest 创建新的自检参数
func NewTSelfTest() *TSelfTest {
	return &TSelfTest{}
}

// Header 获取命令头
func (t *TSelfTest) Header() string {
	return "SELFTEST"
}

// Clause 生成命令子句
func (t *TSelfTest) Clause() *command.Clause {
	return command.TextClause(t.Header())
}

// TCut TSPL切纸参数
type TCut struct {
	BaseTSPLArg
}

// NewTCut 创建新的切纸参数
func NewTCut() *TCut {
	return &TCut{}
}

// Header 获取命令头
func (t *TCut) Header() string {
	return "CUT"
}

// Clause 生成命令子句
func (t *TCut) Clause() *command.Clause {
	return command.TextClause(t.Header())
}

// TCleanBmpFlash TSPL清理位图Flash参数
type TCleanBmpFlash struct {
	BaseTSPLArg
}

// NewTCleanBmpFlash 创建新的清理位图Flash参数
func NewTCleanBmpFlash() *TCleanBmpFlash {
	return &TCleanBmpFlash{}
}

// Header 获取命令头
func (t *TCleanBmpFlash) Header() string {
	return "KILL \"*.*\""
}

// Clause 生成命令子句
func (t *TCleanBmpFlash) Clause() *command.Clause {
	return command.TextClause(t.Header())
}
