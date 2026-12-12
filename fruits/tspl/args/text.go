package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/tspl/types"
	"github.com/prtmax/psdk-go/internal/printertext"
)

// TText TSPL文本参数
type TText struct {
	BaseTSPLArg
	X         int             // 文字起始x坐标
	Y         int             // 文字起始y坐标
	Font      types.Font      // 文字字体(默认TSS16)
	RawFont   string          // 自定义文字字体
	Rotation  types.Rotation  // 文字旋转角度(默认不旋转)
	XMulti    int             // 文字横向放大倍数
	YMulti    int             // 文字纵向放大倍数
	IsBold    bool            // 文字是否加粗(默认不加粗)
	Alignment types.Alignment // 文本对齐
	Content   string          // 打印的文本内容
	Charset   string          // 文本内容编码(默认GBK)
}

// NewTText 创建新的文本参数
func NewTText() *TText {
	return &TText{
		Font:      types.TSS16,
		Rotation:  types.Rotation0,
		XMulti:    1,
		YMulti:    1,
		IsBold:    false,
		Alignment: types.AlignmentDefault,
		Charset:   "GBK",
	}
}

// SetPosition 设置位置
func (t *TText) SetPosition(x, y int) *TText {
	t.X = x
	t.Y = y
	return t
}

// SetFont 设置字体
func (t *TText) SetFont(font types.Font) *TText {
	t.Font = font
	return t
}

// SetRawFont 设置自定义字体
func (t *TText) SetRawFont(font string) *TText {
	t.RawFont = font
	return t
}

// SetRotation 设置旋转角度
func (t *TText) SetRotation(rotation types.Rotation) *TText {
	t.Rotation = rotation
	return t
}

// SetMulti 设置放大倍数
func (t *TText) SetMulti(xMulti, yMulti int) *TText {
	t.XMulti = xMulti
	t.YMulti = yMulti
	return t
}

// SetBold 设置加粗
func (t *TText) SetBold(bold bool) *TText {
	t.IsBold = bold
	return t
}

// SetAlignment 设置对齐方式
func (t *TText) SetAlignment(alignment types.Alignment) *TText {
	t.Alignment = alignment
	return t
}

// SetContent 设置内容
func (t *TText) SetContent(content string) *TText {
	t.Content = content
	return t
}

// SetCharset 设置字符编码
func (t *TText) SetCharset(charset string) *TText {
	t.Charset = charset
	return t
}

// Header 获取命令头
func (t *TText) Header() string {
	return "TEXT"
}

// Clause 生成命令子句
func (t *TText) Clause() *command.Clause {
	fontName := t.Font.Name
	if t.RawFont != "" {
		fontName = t.RawFont
	}

	cmd := fmt.Sprintf("%s %d,%d,\"%s\",%s,%d,%d",
		t.Header(),
		t.X,
		t.Y,
		printertext.Encode(quotedText.Replace(fontName), t.Charset),
		t.Rotation,
		t.XMulti,
		t.YMulti,
	)
	if t.IsBold {
		cmd += ",B1"
	}
	if t.Alignment != types.AlignmentDefault {
		cmd += fmt.Sprintf(",%d", t.Alignment)
	}
	return command.TextClause(cmd + `,"` + printertext.Encode(quotedText.Replace(t.Content), t.Charset) + `"`)
}
