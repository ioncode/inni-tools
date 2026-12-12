package scan

import (
	"image"
	"image/color"
)

// scanStats накапливает гистограмму яркости и статистику цветных чернил при обходе изображения.
type scanStats struct {
	hist  [histSize]int
	total int
	inks  inkTracker
}

// record добавляет один RGB-пиксель в гистограмму и при необходимости учитывает его в трекере чернил.
func (s *scanStats) record(r, g, b uint8) {
	lum := CalcLuma(r, g, b)
	s.hist[lum]++
	s.total++

	hi := max(r, max(g, b))
	lo := min(r, min(g, b))
	isColorInk := (int(hi)-int(lo) > scanSatLimit && hi > MinColorVal) ||
		(b > r && b >= g && int(b)-int(r) >= BlueInkMinDiff)
	if isColorInk && lum < MaxInkLum {
		s.inks.add(r, g, b)
	}
}

func (s scanStats) isPhoto() bool {
	if s.total < minSampleCount {
		return true
	}
	return float64(s.inks.total())/float64(s.total) > maxPhotoColorRatio
}

func (s scanStats) clampThreshold(white, otsu uint8) uint8 {
	lo := uint8(float64(white) * paperCutMin)
	hi := uint8(float64(white) * paperCutMax)
	return min(max(otsu, lo), hi)
}

// collectStats собирает статистику по изображению с заданным адаптивным шагом сетки.
func collectStats(img image.Image, step int) scanStats {
	var stats scanStats
	bounds := img.Bounds()

	switch src := img.(type) {
	case *image.RGBA:
		collectRGBA(src, bounds, step, &stats)
	case *image.NRGBA:
		collectNRGBA(src, bounds, step, &stats)
	case *image.YCbCr:
		collectYCbCr(src, bounds, step, &stats)
	case *image.Gray:
		collectGray(src, bounds, step, &stats)
	default:
		collectGeneric(img, bounds, step, &stats)
	}

	return stats
}

func collectRGBA(src *image.RGBA, bounds image.Rectangle, step int, stats *scanStats) {
	xStep := step * bytesPerRGBA
	for y := bounds.Min.Y; y < bounds.Max.Y; y += step {
		row := (y - src.Rect.Min.Y) * src.Stride
		off := row + (bounds.Min.X-src.Rect.Min.X)*bytesPerRGBA
		for x := bounds.Min.X; x < bounds.Max.X; x += step {
			stats.record(src.Pix[off+chR], src.Pix[off+chG], src.Pix[off+chB])
			off += xStep
		}
	}
}

func collectNRGBA(src *image.NRGBA, bounds image.Rectangle, step int, stats *scanStats) {
	xStep := step * bytesPerRGBA
	for y := bounds.Min.Y; y < bounds.Max.Y; y += step {
		row := (y - src.Rect.Min.Y) * src.Stride
		off := row + (bounds.Min.X-src.Rect.Min.X)*bytesPerRGBA
		for x := bounds.Min.X; x < bounds.Max.X; x += step {
			stats.record(src.Pix[off+chR], src.Pix[off+chG], src.Pix[off+chB])
			off += xStep
		}
	}
}

func collectYCbCr(src *image.YCbCr, bounds image.Rectangle, step int, stats *scanStats) {
	for y := bounds.Min.Y; y < bounds.Max.Y; y += step {
		yRow := (y - src.Rect.Min.Y) * src.YStride
		for x := bounds.Min.X; x < bounds.Max.X; x += step {
			yOff := yRow + (x - src.Rect.Min.X)
			cOff := src.COffset(x, y)
			r, g, b := color.YCbCrToRGB(src.Y[yOff], src.Cb[cOff], src.Cr[cOff])
			stats.record(r, g, b)
		}
	}
}

func collectGray(src *image.Gray, bounds image.Rectangle, step int, stats *scanStats) {
	for y := bounds.Min.Y; y < bounds.Max.Y; y += step {
		row := (y - src.Rect.Min.Y) * src.Stride
		off := row + (bounds.Min.X - src.Rect.Min.X)
		for x := bounds.Min.X; x < bounds.Max.X; x += step {
			v := src.Pix[off]
			stats.record(v, v, v)
			off += step
		}
	}
}

func collectGeneric(img image.Image, bounds image.Rectangle, step int, stats *scanStats) {
	for y := bounds.Min.Y; y < bounds.Max.Y; y += step {
		for x := bounds.Min.X; x < bounds.Max.X; x += step {
			r, g, b := ExtractRGB(img, x, y)
			stats.record(r, g, b)
		}
	}
}
