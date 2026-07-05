package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// TPrint TSPL打印参数
type TPrint struct {
	BaseTSPLArg
	Copies int // 打印份数(默认一份)
}

// NewTPrint 创建新的打印参数
func NewTPrint() *TPrint {
	return &TPrint{
		Copies: 1,
	}
}

// SetCopies 设置打印份数
func (t *TPrint) SetCopies(copies int) *TPrint {
	t.Copies = copies
	return t
}

// Header 获取命令头
func (t *TPrint) Header() string {
	return "PRINT"
}

// Clause 生成命令子句
func (t *TPrint) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s 1,%d", t.Header(), t.Copies)
	return command.TextClause(cmd)
}
