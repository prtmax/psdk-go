package args

import (
	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/cpcl/types"
)

// CPrint CPCL打印参数
type CPrint struct {
	BaseCPCLArg
	Mode types.PrintMode // 打印模式(默认正常打印)
}

// NewCPrint 创建新的打印参数
func NewCPrint() *CPrint {
	return &CPrint{
		Mode: types.PrintModeNormal,
	}
}

// SetMode 设置打印模式
func (c *CPrint) SetMode(mode types.PrintMode) *CPrint {
	c.Mode = mode
	return c
}

// Header 获取命令头
func (c *CPrint) Header() string {
	return c.Mode.String()
}

// Clause 生成命令子句
func (c *CPrint) Clause() *command.Clause {
	return command.TextClause(c.Header())
}
