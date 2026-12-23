package codec

import (
	"image"

	"github.com/ioncode/inni-tools/internal/pdf/media/scan"
)

const (
	localWindowRadius = 16 // Окно 33x33 пикселя для оценки локального фона бумаги
	localBlackDiff    = 32 // Локальный перепад яркости для плотного чёрного шрифта
	localGrayDiff     = 17 // Локальный перепад яркости для антиалиасинга и бледных водяных знаков (грузовик)
)

// lumaIntegral хранит префиксные суммы яркости изображения для расчёта локального фона за O(1).
type lumaIntegral struct {
	sums   []int64
	stride int
	w      int
	h      int
}

// buildLumaIntegral строит интегральное изображение яркости за один проход.
func buildLumaIntegral(img image.Image) lumaIntegral {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	stride := w + minLumaSpan
	sums := make([]int64, stride*(h+minLumaSpan))

	for y := range h {
		rowSum := int64(0)
		currRow := (y + minLumaSpan) * stride
		prevRow := y * stride
		srcY := b.Min.Y + y

		for x := range w {
			r, g, bl := scan.ExtractRGB(img, b.Min.X+x, srcY)
			rowSum += int64(scan.CalcLuma(r, g, bl))
			sums[currRow+x+minLumaSpan] = sums[prevRow+x+minLumaSpan] + rowSum
		}
	}

	return lumaIntegral{
		sums:   sums,
		stride: stride,
		w:      w,
		h:      h,
	}
}

// localMean возвращает среднюю яркость в окрестности точки (x, y) в локальных координатах [0..w), [0..h).
func (li *lumaIntegral) localMean(x, y int) uint8 {
	x0 := max(0, x-localWindowRadius)
	y0 := max(0, y-localWindowRadius)
	x1 := min(li.w-minLumaSpan, x+localWindowRadius) + minLumaSpan
	y1 := min(li.h-minLumaSpan, y+localWindowRadius) + minLumaSpan

	area := int64((x1 - x0) * (y1 - y0))
	total := li.sums[y1*li.stride+x1] -
		li.sums[y0*li.stride+x1] -
		li.sums[y1*li.stride+x0] +
		li.sums[y0*li.stride+x0]

	return uint8(total / area)
}
