package args

import (
	"fmt"
	"strings"

	"github.com/prtmax/psdk-go/frame/father/command"
	"github.com/prtmax/psdk-go/fruits/tspl/types"
)

var quotedText = strings.NewReplacer("\r", " ", "\n", " ", `"`, `\["]`)

// TBarCode TSPL条码参数
type TBarCode struct {
	BaseTSPLArg
	X        int            // 条码起始x坐标
	Y        int            // 条码起始y坐标
	CodeType string         // 条码类型
	Height   int            // 条码高度
	Readable int            // 是否显示可读文字 0:不显示 1:显示
	Rotation types.Rotation // 条码旋转角度
	Narrow   int            // 窄条宽度
	Wide     int            // 宽条宽度
	Content  string         // 条码内容
}

// NewTBarCode 创建新的条码参数
func NewTBarCode() *TBarCode {
	return &TBarCode{
		CodeType: "128",
		Height:   40,
		Readable: 1,
		Rotation: types.Rotation0,
		Narrow:   2,
		Wide:     2,
	}
}

// SetPosition 设置位置
func (t *TBarCode) SetPosition(x, y int) *TBarCode {
	t.X = x
	t.Y = y
	return t
}

// SetCodeType 设置条码类型
func (t *TBarCode) SetCodeType(codeType string) *TBarCode {
	t.CodeType = codeType
	return t
}

// SetHeight 设置高度
func (t *TBarCode) SetHeight(height int) *TBarCode {
	t.Height = height
	return t
}

// SetReadable 设置是否显示可读文字
func (t *TBarCode) SetReadable(readable int) *TBarCode {
	t.Readable = readable
	return t
}

// SetRotation 设置旋转角度
func (t *TBarCode) SetRotation(rotation types.Rotation) *TBarCode {
	t.Rotation = rotation
	return t
}

// SetWidth 设置条码宽度
func (t *TBarCode) SetWidth(narrow, wide int) *TBarCode {
	t.Narrow = narrow
	t.Wide = wide
	return t
}

// SetContent 设置内容
func (t *TBarCode) SetContent(content string) *TBarCode {
	t.Content = content
	return t
}

// Header 获取命令头
func (t *TBarCode) Header() string {
	return "BARCODE"
}

// Clause 生成命令子句
func (t *TBarCode) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d,%d,\"%s\",%d,%d,%s,%d,%d,\"%s\"",
		t.Header(),
		t.X,
		t.Y,
		quotedText.Replace(t.CodeType),
		t.Height,
		t.Readable,
		t.Rotation,
		t.Narrow,
		t.Wide,
		quotedText.Replace(t.Content),
	)

	return command.TextClause(cmd)
}

// TQRCode TSPL二维码参数
type TQRCode struct {
	BaseTSPLArg
	X         int            // 二维码起始x坐标
	Y         int            // 二维码起始y坐标
	ECCLevel  string         // 纠错等级 L,M,Q,H
	CellWidth int            // 单元格宽度
	Mode      string         // 模式 A(自动) M(手动)
	Rotation  types.Rotation // 旋转角度
	Model     string         // 模型 M1,M2
	Mask      string         // 掩码
	Version   int            // QR version (1-40); zero leaves it to the printer.
	Content   string         // 二维码内容
}

// NewTQRCode 创建新的二维码参数
func NewTQRCode() *TQRCode {
	return &TQRCode{
		ECCLevel:  "M",
		CellWidth: 4,
		Mode:      "A",
		Rotation:  types.Rotation0,
		Model:     "M2",
		Mask:      "S7",
	}
}

// SetPosition 设置位置
func (t *TQRCode) SetPosition(x, y int) *TQRCode {
	t.X = x
	t.Y = y
	return t
}

// SetECCLevel 设置纠错等级
func (t *TQRCode) SetECCLevel(level string) *TQRCode {
	t.ECCLevel = level
	return t
}

// SetCellWidth 设置单元格宽度
func (t *TQRCode) SetCellWidth(width int) *TQRCode {
	t.CellWidth = width
	return t
}

// SetRotation 设置旋转角度
func (t *TQRCode) SetRotation(rotation types.Rotation) *TQRCode {
	t.Rotation = rotation
	return t
}

// SetContent 设置内容
func (t *TQRCode) SetContent(content string) *TQRCode {
	t.Content = content
	return t
}

func (t *TQRCode) SetVersion(version int) *TQRCode {
	t.Version = version
	return t
}

// Header 获取命令头
func (t *TQRCode) Header() string {
	return "QRCODE"
}

// Clause 生成命令子句
func (t *TQRCode) Clause() *command.Clause {
	version := ""
	if t.Version != 0 {
		version = fmt.Sprintf(",V%d", t.Version)
	}
	cmd := fmt.Sprintf("%s %d,%d,%s,%d,%s,%s,%s,%s%s,\"%s\"",
		t.Header(),
		t.X,
		t.Y,
		t.ECCLevel,
		t.CellWidth,
		t.Mode,
		t.Rotation,
		t.Model,
		t.Mask,
		version,
		quotedText.Replace(t.Content),
	)

	return command.TextClause(cmd)
}
