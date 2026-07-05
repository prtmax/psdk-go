package args

import (
	"fmt"

	"github.com/prtmax/psdk-go/frame/father/command"
)

// ImageMode TSPL图片模式枚举
type ImageMode int

const (
	// ImageModeOverwrite 覆盖模式
	ImageModeOverwrite ImageMode = 0
	// ImageModeOr 或模式
	ImageModeOr ImageMode = 1
	// ImageModeXor 异或模式
	ImageModeXor ImageMode = 2
)

// GetMode 获取模式值
func (m ImageMode) GetMode() int {
	return int(m)
}

// TImage TSPL图片参数
type TImage struct {
	BaseTSPLArg
	X             int       // 图片起始X坐标
	Y             int       // 图片起始Y坐标
	ImageData     []byte    // 图片数据
	Compress      bool      // 图片是否压缩(默认不压缩)
	Reverse       bool      // 图片是否反色(默认不反色)
	Mode          ImageMode // 模式
	GrayThreshold int       // 二值化0-255(默认190)
	Width         int       // 图片宽度
	Height        int       // 图片高度
}

// NewTImage 创建新的图片参数
func NewTImage() *TImage {
	return &TImage{
		Compress:      false,
		Reverse:       false,
		Mode:          ImageModeOverwrite,
		GrayThreshold: 190,
	}
}

// SetPosition 设置位置
func (t *TImage) SetPosition(x, y int) *TImage {
	t.X = x
	t.Y = y
	return t
}

// SetImageData 设置图片数据
func (t *TImage) SetImageData(data []byte) *TImage {
	t.ImageData = data
	return t
}

// SetCompress 设置是否压缩
func (t *TImage) SetCompress(compress bool) *TImage {
	t.Compress = compress
	return t
}

// SetReverse 设置是否反色
func (t *TImage) SetReverse(reverse bool) *TImage {
	t.Reverse = reverse
	return t
}

// SetMode 设置模式
func (t *TImage) SetMode(mode ImageMode) *TImage {
	t.Mode = mode
	return t
}

// SetGrayThreshold 设置二值化阈值
func (t *TImage) SetGrayThreshold(threshold int) *TImage {
	t.GrayThreshold = threshold
	return t
}

// SetSize 设置图片尺寸
func (t *TImage) SetSize(width, height int) *TImage {
	t.Width = width
	t.Height = height
	return t
}

// Header 获取命令头
func (t *TImage) Header() string {
	return "BITMAP"
}

// Clause 生成命令子句
func (t *TImage) Clause() *command.Clause {
	// 计算字节宽度
	var byteWidth int
	if t.Width%8 == 0 {
		byteWidth = t.Width / 8
	} else {
		byteWidth = t.Width/8 + 1
	}

	var cmd string
	if t.Compress {
		cmd = fmt.Sprintf("%s %d,%d,%d,%d,3,%d",
			t.Header(), t.X, t.Y, byteWidth, t.Height, len(t.ImageData))
	} else {
		cmd = fmt.Sprintf("%s %d,%d,%d,%d,%d",
			t.Header(), t.X, t.Y, byteWidth, t.Height, t.Mode.GetMode())
	}

	// 组合命令和图片数据
	combinedData := make([]byte, 0)
	combinedData = append(combinedData, []byte(cmd)...)
	combinedData = append(combinedData, byte(','))
	combinedData = append(combinedData, t.ImageData...)
	combinedData = append(combinedData, []byte("\r\n")...)

	return command.BinaryClause(combinedData)
}

// TPutImage TSPL放置图片参数
type TPutImage struct {
	BaseTSPLArg
	X         int    // 图片起始X坐标
	Y         int    // 图片起始Y坐标
	ImageName string // 图片名称
}

// NewTPutImage 创建新的放置图片参数
func NewTPutImage() *TPutImage {
	return &TPutImage{}
}

// SetPosition 设置位置
func (t *TPutImage) SetPosition(x, y int) *TPutImage {
	t.X = x
	t.Y = y
	return t
}

// SetImageName 设置图片名称
func (t *TPutImage) SetImageName(name string) *TPutImage {
	t.ImageName = name
	return t
}

// Header 获取命令头
func (t *TPutImage) Header() string {
	return "PUTBMP"
}

// Clause 生成命令子句
func (t *TPutImage) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s %d,%d,\"%s\"", t.Header(), t.X, t.Y, t.ImageName)
	return command.TextClause(cmd)
}

// TDownloadBmp TSPL下载位图参数
type TDownloadBmp struct {
	BaseTSPLArg
	FileName  string // 文件名
	ImageData []byte // 图片数据
}

// NewTDownloadBmp 创建新的下载位图参数
func NewTDownloadBmp() *TDownloadBmp {
	return &TDownloadBmp{}
}

// SetFileName 设置文件名
func (t *TDownloadBmp) SetFileName(name string) *TDownloadBmp {
	t.FileName = name
	return t
}

// SetImageData 设置图片数据
func (t *TDownloadBmp) SetImageData(data []byte) *TDownloadBmp {
	t.ImageData = data
	return t
}

// Header 获取命令头
func (t *TDownloadBmp) Header() string {
	return "DOWNLOAD"
}

// Clause 生成命令子句
func (t *TDownloadBmp) Clause() *command.Clause {
	cmd := fmt.Sprintf("%s \"%s\",%d", t.Header(), t.FileName, len(t.ImageData))

	// 组合命令和图片数据
	combinedData := make([]byte, 0)
	combinedData = append(combinedData, []byte(cmd)...)
	combinedData = append(combinedData, []byte("\r\n")...)
	combinedData = append(combinedData, t.ImageData...)

	return command.BinaryClause(combinedData)
}
