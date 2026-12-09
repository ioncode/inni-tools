package media

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"

	"golang.org/x/image/draw"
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
