package scan

import (
	"fmt"
	"image"
)

type Analysis struct {
	IsScan           bool
	BitsPerComponent int
	Threshold        uint8
	AccentRGB        [RGBCount]uint8
	WhiteLevel       uint8
	HasAccent        bool
}

// Analyze определяет, является ли изображение отсканированным документом,
// выбирает оптимальную битность (2 или 4 бита), порог бинаризации и акцентный цвет.
func Analyze(img image.Image) Analysis {
	if img == nil {
		return Analysis{}
	}

	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < minScanDim || h < minScanDim {
		return Analysis{}
	}

	step := max(minSampleStep, max(w, h)/targetGridDivisor)
	stats := collectStats(img, step)
	if stats.isPhoto() {
		fmt.Printf("[SCAN DEBUG] rejected by isPhoto: total=%d inksTotal=%d\n", stats.total, stats.inks.total())
		return Analysis{}
	}

	white := findPercentile(stats.hist, stats.total, paperPercentile)
	otsu := otsuThreshold(stats.hist, stats.total)
	isScan, midRatio, peakShadeRatio := evaluateHistogram(stats.hist, stats.total, otsu, white)
	if !isScan {
		fmt.Printf("[SCAN DEBUG] rejected by histogram: total=%d white=%d otsu=%d midRatio=%.4f peakShade=%.4f\n",
			stats.total, white, otsu, midRatio, peakShadeRatio)
		return Analysis{}
	}

	thresh := stats.clampThreshold(white, otsu)
	if int(white)-int(thresh) < minScanContrast {
		fmt.Printf("[SCAN DEBUG] rejected by contrast: white=%d otsu=%d thresh=%d diff=%d\n",
			white, otsu, thresh, int(white)-int(thresh))
		return Analysis{}
	}

	accent, hasAccent := stats.inks.resolve(stats.total)
	bpc := BitsPerComponent2Bit
	if midRatio > simpleScanMaxMidtone || peakShadeRatio > simpleScanMaxPeak {
		bpc = BitsPerComponent4Bit
	}

	return Analysis{
		IsScan:           true,
		BitsPerComponent: bpc,
		Threshold:        thresh,
		AccentRGB:        accent,
		WhiteLevel:       white,
		HasAccent:        hasAccent,
	}
}
