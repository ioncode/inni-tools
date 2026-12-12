package scan

import "image"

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
	var accentCount int
	var sumR, sumG, sumB int64

	for y := bounds.Min.Y; y < bounds.Max.Y; y += sampleStep {
		for x := bounds.Min.X; x < bounds.Max.X; x += sampleStep {
			r, g, b := ExtractRGB(img, x, y)
			lum := CalcLuma(r, g, b)
			hist[lum]++
			totalSamples++

			hi := max(r, max(g, b))
			lo := min(r, min(g, b))
			if int(hi)-int(lo) > scanSatLimit && hi > MinColorVal && lum < MaxInkLum {
				accentCount++
				sumR += int64(r)
				sumG += int64(g)
				sumB += int64(b)
			}
		}
	}

	if totalSamples < minSampleCount {
		return Analysis{}
	}

	if float64(accentCount)/float64(totalSamples) > maxPhotoColorRatio {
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

	var hasAccent bool
	var accentRGB [RGBCount]uint8
	if accentCount > 0 && darkSamples > 0 {
		if float64(accentCount)/float64(darkSamples) >= minAccentRatio {
			hasAccent = true
			cnt := int64(accentCount)
			rawAccent := [RGBCount]uint8{
				uint8(sumR / cnt),
				uint8(sumG / cnt),
				uint8(sumB / cnt),
			}
			accentRGB = BoostInkColor(rawAccent)
		}
	}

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
