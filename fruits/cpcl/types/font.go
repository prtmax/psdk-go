package types

// Font CPCL字体定义
type Font struct {
	Ex     int // 水平放大倍数
	Ey     int // 垂直放大倍数
	Family int // 字体族
	Size   int // 字体大小
	Height int // 字体高度
}

// 预定义字体常量
var (
	// TSS16 16点阵字体
	TSS16 = Font{Ex: 1, Ey: 1, Family: 55, Size: 0, Height: 16}
	// TSS20 20点阵字体
	TSS20 = Font{Ex: 1, Ey: 1, Family: 6, Size: 0, Height: 20}
	// TSS20MAX1 20点阵放大一倍
	TSS20MAX1 = Font{Ex: 2, Ey: 2, Family: 6, Size: 0, Height: 40}
	// TSS24 24点阵字体
	TSS24 = Font{Ex: 1, Ey: 1, Family: 24, Size: 0, Height: 24}
	// TSS28 28点阵字体
	TSS28 = Font{Ex: 1, Ey: 1, Family: 7, Size: 0, Height: 28}
	// TSS32 32点阵字体
	TSS32 = Font{Ex: 1, Ey: 1, Family: 4, Size: 0, Height: 32}
	// TSS24MAX1 24点阵放大一倍
	TSS24MAX1 = Font{Ex: 2, Ey: 2, Family: 24, Size: 0, Height: 48}
	// TSS28MAX1 28点阵放大一倍
	TSS28MAX1 = Font{Ex: 2, Ey: 2, Family: 7, Size: 0, Height: 56}
	// TSS32MAX1 32点阵放大一倍
	TSS32MAX1 = Font{Ex: 2, Ey: 2, Family: 4, Size: 0, Height: 64}
	// TSS24MAX2 24点阵放大两倍
	TSS24MAX2 = Font{Ex: 3, Ey: 3, Family: 24, Size: 0, Height: 72}
	// TSS28MAX2 28点阵放大两倍
	TSS28MAX2 = Font{Ex: 3, Ey: 3, Family: 7, Size: 0, Height: 84}
	// TSS32MAX2 32点阵放大两倍
	TSS32MAX2 = Font{Ex: 3, Ey: 3, Family: 4, Size: 0, Height: 96}
)
