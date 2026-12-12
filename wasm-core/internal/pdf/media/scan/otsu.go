package scan

// otsuThreshold вычисляет оптимальный порог бинаризации методом Отсу по гистограмме яркости.
func otsuThreshold(hist [histSize]int, total int) uint8 {
	var sumTotal, sumB, maxVar float64
	for lvl := range histSize {
		sumTotal += float64(lvl * hist[lvl])
	}

	var wB int
	var bestThresh uint8
	for lvl := range histSize {
		wB += hist[lvl]
		if wB == 0 {
			continue
		}
		wF := total - wB
		if wF == 0 {
			break
		}

		sumB += float64(lvl * hist[lvl])
		diff := sumB/float64(wB) - (sumTotal-sumB)/float64(wF)
		if betweenVar := float64(wB) * float64(wF) * diff * diff; betweenVar > maxVar {
			maxVar, bestThresh = betweenVar, uint8(lvl)
		}
	}

	return bestThresh
}
