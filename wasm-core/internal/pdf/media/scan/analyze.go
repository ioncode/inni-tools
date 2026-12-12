package scan

import (
	"fmt"
	"image"
)

// Analysis содержит параметры, вычисленные при анализе отсканированной страницы.
type Analysis struct {
	IsScan     bool
	Threshold  uint8
	AccentRGB  [RGBCount]uint8
	WhiteLevel uint8
	HasAccent  bool
}

// Analyze анализирует изображение, определяя, является ли оно сканом,
// вычисляя оптимальный порог бинаризации и наличие цветного акцента.
func Analyze(img image.Image) Analysis {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w < minScanDim || h < minScanDim {
		return Analysis{}
	}

	var hist [histSize]int
	var totalSamples int
	var inks inkTracker
	var maxDiff int
	var sampleR, sampleG, sampleB uint8

	for y := bounds.Min.Y; y < bounds.Max.Y; y += sampleStep {
		for x := bounds.Min.X; x < bounds.Max.X; x += sampleStep {
			r, g, b := ExtractRGB(img, x, y)
			lum := CalcLuma(r, g, b)
			hist[lum]++
			totalSamples++

			hi := max(r, max(g, b))
			lo := min(r, min(g, b))
			if lum < MaxInkLum {
				if d := int(hi) - int(lo); d > maxDiff {
					maxDiff, sampleR, sampleG, sampleB = d, r, g, b
				}
			}

			isColorInk := (int(hi)-int(lo) > scanSatLimit && hi > MinColorVal) ||
				(max(g, b) > r && int(max(g, b))-int(r) >= BlueInkMinDiff)
			if isColorInk && lum < MaxInkLum {
				inks.add(r, g, b)
			}

		}
	}

	if totalSamples < minSampleCount {
		return Analysis{}
	}

	if float64(inks.total())/float64(totalSamples) > maxPhotoColorRatio {
		return Analysis{}
	}

	whiteLevel := findPercentile(hist, totalSamples, paperPercentile)
	otsu := otsuThreshold(hist, totalSamples)

	var bgCnt, fgCnt, midCnt int
	lowBand, highBand := int(otsu)-otsuBandOffset, int(otsu)+otsuBandOffset
	for lvl, cnt := range hist {
		switch {
		case lvl < lowBand:
			fgCnt += cnt
		case lvl > highBand:
			bgCnt += cnt
		default:
			midCnt += cnt
		}
	}
	totF := float64(totalSamples)
	if float64(bgCnt)/totF < minBackgroundRatio || float64(fgCnt)/totF < minForegroundRatio || float64(midCnt)/totF > maxMidtoneRatio {
		return Analysis{}
	}

	lowBound := uint8(float64(whiteLevel) * paperCutMin)
	highBound := uint8(float64(whiteLevel) * paperCutMax)
	thresh := min(max(otsu, lowBound), highBound)

	if int(whiteLevel)-int(thresh) < minScanContrast {
		return Analysis{}
	}

	var darkSamples int
	for lvl := minLumaVal; lvl < int(thresh); lvl++ {
		darkSamples += hist[lvl]
	}

	accentRGB, hasAccent := inks.resolve(darkSamples)

	fmt.Printf("[scan-debug] size=%dx%d white=%d otsu=%d thresh=%d dark=%d blue=%d red=%d maxDiff=%d sampleRGB=[%d %d %d]\n",
		w, h, whiteLevel, otsu, thresh, darkSamples, inks.blue.count, inks.red.count, maxDiff, sampleR, sampleG, sampleB)

	return Analysis{
		IsScan:     true,
		Threshold:  thresh,
		AccentRGB:  accentRGB,
		WhiteLevel: whiteLevel,
		HasAccent:  hasAccent,
	}
}

// findPercentile возвращает уровень яркости, соответствующий заданному процентилю.
func findPercentile(hist [histSize]int, total int, pct float64) uint8 {
	target := int(float64(total) * pct)
	var acc int
	for lvl := minLumaVal; lvl < histSize; lvl++ {
		acc += hist[lvl]
		if acc >= target {
			return uint8(lvl)
		}
	}
	return maxLumaVal
}

// otsuThreshold вычисляет глобальный порог бинаризации методом Отсу.
func otsuThreshold(hist [histSize]int, total int) uint8 {
	var sumTotal float64
	for lvl := minLumaVal; lvl < histSize; lvl++ {
		sumTotal += float64(lvl * hist[lvl])
	}

	var sumB float64
	var wB int
	var maxVar float64
	var bestThresh uint8

	for lvl := minLumaVal; lvl < histSize; lvl++ {
		wB += hist[lvl]
		if wB == 0 {
			continue
		}
		wF := total - wB
		if wF == 0 {
			break
		}

		sumB += float64(lvl * hist[lvl])
		mB := sumB / float64(wB)
		mF := (sumTotal - sumB) / float64(wF)

		diff := mB - mF
		betweenVar := float64(wB) * float64(wF) * diff * diff
		if betweenVar > maxVar {
			maxVar = betweenVar
			bestThresh = uint8(lvl)
		}
	}

	return bestThresh
}
