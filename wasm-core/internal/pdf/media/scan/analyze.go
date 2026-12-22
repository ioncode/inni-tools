package scan

import "image"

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
		return Analysis{}
	}

	white := findPercentile(stats.hist, stats.total, paperPercentile)
	otsu := otsuThreshold(stats.hist, stats.total)
	isScan, midRatio := evaluateHistogram(stats.hist, stats.total, otsu)
	if !isScan {
		return Analysis{}
	}

	thresh := stats.clampThreshold(white, otsu)
	if int(white)-int(thresh) < minScanContrast {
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
