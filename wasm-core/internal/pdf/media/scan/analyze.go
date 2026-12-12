package scan

import "image"

type Analysis struct {
	IsScan     bool
	Threshold  uint8
	AccentRGB  [RGBCount]uint8
	WhiteLevel uint8
	HasAccent  bool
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
	if !hasScanHistogramProfile(stats.hist, stats.total, otsu) {
		return Analysis{}
	}

	thresh := stats.clampThreshold(white, otsu)
	if int(white)-int(thresh) < minScanContrast {
		return Analysis{}
	}

	dark := countDarkSamples(stats.hist, thresh)
	accent, hasAccent := stats.inks.resolve(dark)

	return Analysis{
		IsScan:     true,
		Threshold:  thresh,
		AccentRGB:  accent,
		WhiteLevel: white,
		HasAccent:  hasAccent,
	}
}
