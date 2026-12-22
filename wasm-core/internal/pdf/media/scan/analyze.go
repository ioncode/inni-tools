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

func Analyze(img image.Image) Analysis {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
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
	isScan, midRatio := evaluateHistogram(stats.hist, stats.total, otsu)
	if !isScan {
		fmt.Printf("[SCAN DEBUG] rejected by histogram: total=%d white=%d otsu=%d midRatio=%.4f\n",
			stats.total, white, otsu, midRatio)
		return Analysis{}
	}

	thresh := stats.clampThreshold(white, otsu)
	if int(white)-int(thresh) < minScanContrast {
		fmt.Printf("[SCAN DEBUG] rejected by contrast: white=%d otsu=%d thresh=%d diff=%d\n",
			white, otsu, thresh, int(white)-int(thresh))
		return Analysis{}
	}

	dark := countDarkSamples(stats.hist, thresh)
	accent, hasAccent := stats.inks.resolve(dark)

	bpc := BitsPerComponent2Bit
	if midRatio > simpleScanMaxMidtone {
		bpc = BitsPerComponent4Bit
	}

	return Analysis{
		IsScan:           true,
		Threshold:        thresh,
		AccentRGB:        accent,
		WhiteLevel:       white,
		HasAccent:        hasAccent,
		BitsPerComponent: bpc,
	}
}
