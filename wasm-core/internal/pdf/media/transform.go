package media

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"

	"github.com/ioncode/inni-tools/internal/pdf/media/scan"
	"github.com/ioncode/inni-tools/internal/pdf/media/scan/codec"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"golang.org/x/image/draw"
)

const (
	minScanMaxDim      = 3200 // 2-бит (ModeBalanced): ~275 DPI для A4
	maxModeScanMaxDim  = 2400 // 2-бит (ModeMax):      3200 * 3/4 = 2400 (~205 DPI)
	minScan4BitMaxDim  = 2000 // 4-бит (ModeBalanced): 3200 * 5/8 = 2000 (~170 DPI)
	maxModeScan4BitDim = 1500 // 4-бит (ModeMax):      2000 * 3/4 = 1500 (~130 DPI)
)

// encodeOptions задаёт параметры масштабирования и сжатия изображения.
type encodeOptions struct {
	MaxDim  int // Максимальный размер по большей стороне (0 — без уменьшения)
	Quality int // Качество JPEG (1..100)
}

// transformAndEncodeJPEG уменьшает изображение при превышении MaxDim,
// накладывает его на непрозрачный белый фон (если есть альфа-канал) и кодирует в JPEG.
func transformAndEncodeJPEG(img image.Image, opts encodeOptions) (data []byte, width, height int, wasResized bool, err error) {
	if img == nil {
		return nil, 0, 0, false, fmt.Errorf("media: nil image passed to transform")
	}

	bounds := img.Bounds()
	srcW := bounds.Dx()
	srcH := bounds.Dy()
	if srcW <= 0 || srcH <= 0 {
		return nil, 0, 0, false, fmt.Errorf("%w: non-positive image bounds %dx%d", ErrInvalidImageHeader, srcW, srcH)
	}

	targetW, targetH := computeTargetDimensions(srcW, srcH, opts.MaxDim)
	if targetW != srcW || targetH != srcH {
		img = resizeImage(img, targetW, targetH)
		wasResized = true
	}

	// Перед кодированием в JPEG убираем прозрачность наложением на белый фон,
	// чтобы полупрозрачные области не превращались в чёрные прямоугольники.
	opaqueImg := flattenOnWhite(img)

	quality := opts.Quality
	if quality <= 0 || quality > 100 {
		quality = 75
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, opaqueImg, &jpeg.Options{Quality: quality}); err != nil {
		return nil, 0, 0, wasResized, fmt.Errorf("media: jpeg encode failed: %w", err)
	}

	return buf.Bytes(), targetW, targetH, wasResized, nil
}

// computeTargetDimensions пропорционально вписывает размеры (w, h) в квадрат maxDim x maxDim.
// Изображения, которые уже меньше или равны maxDim, не увеличиваются.
func computeTargetDimensions(w, h, maxDim int) (int, int) {
	if maxDim <= 0 || (w <= maxDim && h <= maxDim) {
		return w, h
	}

	if w >= h {
		newW := maxDim
		newH := int(float64(h) * float64(maxDim) / float64(w))
		if newH < 1 {
			newH = 1
		}
		return newW, newH
	}

	newH := maxDim
	newW := int(float64(w) * float64(maxDim) / float64(h))
	if newW < 1 {
		newW = 1
	}
	return newW, newH
}

// resizeImage выполняет высококачественное масштабирование с помощью CatmullRom.
func resizeImage(src image.Image, dstW, dstH int) image.Image {
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	return dst
}

// flattenOnWhite композитит изображение поверх чисто белого фона, если у него есть альфа-канал.
func flattenOnWhite(img image.Image) image.Image {
	if isOpaque(img) {
		return img
	}

	bounds := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), img, bounds.Min, draw.Over)
	return dst
}

// isOpaque быстро проверяет, гарантирует ли цветовая модель непрозрачность изображения.
func isOpaque(img image.Image) bool {
	if o, ok := img.(interface{ Opaque() bool }); ok {
		return o.Opaque()
	}
	return false
}

// transformAndEncodeScan проверяет, является ли изображение сканом документа,
// и при необходимости масштабирует и сжимает его в 1-bit Gray или 2-bit Indexed Flate.
func transformAndEncodeScan(img image.Image, maxDim int, bestCompression bool) (
	data []byte,
	width, height, bpc int,
	cs types.Object,
	palette []byte,
	isScan, wasResized bool,
	err error,
) {
	if img == nil {
		return nil, 0, 0, 0, nil, nil, false, false, fmt.Errorf("media: nil image passed to scan transform")
	}

	bounds := img.Bounds()
	srcW := bounds.Dx()
	srcH := bounds.Dy()
	if srcW <= 0 || srcH <= 0 {
		return nil, 0, 0, 0, nil, nil, false, false, fmt.Errorf("%w: non-positive image bounds %dx%d", ErrInvalidImageHeader, srcW, srcH)
	}

	analysis := scan.Analyze(img)
	if !analysis.IsScan {
		return nil, 0, 0, 0, nil, nil, false, false, nil
	}

	// Убираем прозрачность наложением на белый фон перед бинаризацией/палитризацией
	opaqueImg := flattenOnWhite(img)

	scanLimit := minScanMaxDim
	if bestCompression {
		scanLimit = maxModeScanMaxDim
	}
	if analysis.BitsPerComponent == scan.BitsPerComponent4Bit {
		scanLimit = minScan4BitMaxDim
		if bestCompression {
			scanLimit = maxModeScan4BitDim
		}
	}

	scanMaxDim := maxDim
	if scanMaxDim > 0 && scanMaxDim < scanLimit {
		scanMaxDim = scanLimit
	}

	targetW, targetH := computeTargetDimensions(srcW, srcH, scanMaxDim)
	if targetW != srcW || targetH != srcH {
		opaqueImg = resizeScanImage(opaqueImg, targetW, targetH)
		wasResized = true
	}

	res, err := codec.Encode(opaqueImg, analysis, bestCompression)
	if err != nil {
		return nil, 0, 0, 0, nil, nil, true, wasResized, fmt.Errorf("media: scan encode failed: %w", err)
	}

	if res.Palette != nil {
		maxPaletteIdx := len(res.Palette)/scan.RGBCount - 1
		cs = types.Array{
			types.Name("Indexed"),
			types.Name("DeviceRGB"),
			types.Integer(maxPaletteIdx),
			types.StringLiteral(string(res.Palette)),
		}
	} else {
		cs = types.Name("DeviceGray")
	}

	return res.Data, res.Width, res.Height, res.BitsPerComponent, cs, res.Palette, true, wasResized, nil
}

// resizeScanImage быстро масштабирует скан с использованием целочисленного ApproxBiLinear
// и прямой записи (draw.Src), избегая тяжёлой бикубической интерполяции CatmullRom.
func resizeScanImage(src image.Image, dstW, dstH int) image.Image {
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	return dst
}
