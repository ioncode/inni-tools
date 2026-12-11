package scan

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/color"
	"math"
)

// Mode определяет целевой режим кодирования скана.
type Mode int

const (
	ModeNone    Mode = iota // Обычное фото / иллюстрация (не скан)
	ModeBW1Bit              // Чисто чёрно-белый скан (1-bit DeviceGray)
	Mode2BitPal             // Скан с цветными акцентами — печати, подписи (2-bit Indexed)
)

const (
	// Геометрия и прореживание при анализе
	minScanDimensionPx = 64
	analysisSampleSize = 1000
	histSize           = 256

	// Детекция цветных чернил и печатей
	analyzeColorSatThreshold = 16
	packColorSatThreshold    = 15
	colorMaxChannelThreshold = 45
	packColorMaxLum          = 238
	maxPhotoColoredRatio     = 0.22
	minStampColoredRatio     = 0.0002
	inkBoostMultiplier       = 2
	minInkChannelValue       = 20

	// Пороги гистограммы (Отсу и соотношение фон/текст)
	defaultOtsuThreshold = 128
	otsuBandOffset       = 25
	minBackgroundRatio   = 0.50
	minForegroundRatio   = 0.004
	maxMidtoneRatio      = 0.24
	minPaperBrightness   = 175
	maxChannelValue      = 255
	paperThresholdFactor = 0.82

	// Упаковка битов и палитра 2-bit Indexed
	bitsPerComponent1Bit = 1
	bitsPerComponent2Bit = 2
	pixelsPerByte1Bit    = 8
	pixelsPerByte2Bit    = 4
	bitMask1Bit          = 7
	bitMask2Bit          = 3
	bitsPerPixel2Bit     = 2
	maxBitShift2Bit      = 6
	rgbChannels          = 3

	paletteWhiteLevel    = 255
	paletteAntiAliasGray = 95
	paletteBlackText     = 10
	softBandLowOffset    = 24
	softBandHighOffset   = 10

	// Коэффициенты яркости ITU-R BT.601
	lumWeightR   = 299
	lumWeightG   = 587
	lumWeightB   = 114
	lumRoundBias = 500
	lumDivisor   = 1000
)

// Analysis содержит результат классификации изображения и параметры пороговой обработки.
type Analysis struct {
	IsScan     bool
	Mode       Mode
	Threshold  uint8 // Адаптивный порог яркости (0..255)
	AccentRGB  [rgbChannels]uint8
	WhiteLevel uint8
}

// EncodeResult содержит готовый для записи в PDF поток Flate-данных и метаданные.
type EncodeResult struct {
	Data             []byte
	Width            int
	Height           int
	BitsPerComponent int
	Palette          []byte // nil для 1-bit DeviceGray; 12 байт (4 RGB-цвета) для 2-bit Indexed
}

// Analyze оценивает гистограмму яркости и насыщенности изображения,
// чтобы отличить сканы документов от фотографий.
func Analyze(img image.Image) Analysis {
	if img == nil {
		return Analysis{}
	}
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w < minScanDimensionPx || h < minScanDimensionPx {
		return Analysis{}
	}

	step := 1
	if maxSide := max(w, h); maxSide > analysisSampleSize {
		step = maxSide / analysisSampleSize
	}

	var hist [histSize]int
	var totalSamples int
	var coloredSamples int
	var sumR, sumG, sumB int64

	for y := bounds.Min.Y; y < bounds.Max.Y; y += step {
		for x := bounds.Min.X; x < bounds.Max.X; x += step {
			r, g, b := rgb8(img.At(x, y))
			lum := luminance(r, g, b)
			hist[lum]++
			totalSamples++

			maxC := max(r, max(g, b))
			minC := min(r, min(g, b))
			sat := int(maxC) - int(minC)

			if sat > analyzeColorSatThreshold && maxC > colorMaxChannelThreshold {
				coloredSamples++
				sumR += int64(r)
				sumG += int64(g)
				sumB += int64(b)
			}
		}
	}

	if totalSamples == 0 {
		return Analysis{}
	}

	coloredRatio := float64(coloredSamples) / float64(totalSamples)
	if coloredRatio > maxPhotoColoredRatio {
		return Analysis{}
	}

	otsu := otsuThreshold(hist, totalSamples)

	var bgCount, fgCount, midCount int
	var bgSum int64
	lowBand := int(otsu) - otsuBandOffset
	highBand := int(otsu) + otsuBandOffset

	for l := range histSize {
		c := hist[l]
		switch {
		case l < lowBand:
			fgCount += c
		case l > highBand:
			bgCount += c
		default:
			midCount += c
		}
		if l >= int(otsu) {
			bgSum += int64(l) * int64(c)
		}
	}

	bgRatio := float64(bgCount) / float64(totalSamples)
	fgRatio := float64(fgCount) / float64(totalSamples)
	midRatio := float64(midCount) / float64(totalSamples)

	if bgRatio < minBackgroundRatio || fgRatio < minForegroundRatio || midRatio > maxMidtoneRatio {
		return Analysis{}
	}

	totalBg := totalSamples - fgCount
	whiteLevel := uint8(maxChannelValue)
	if totalBg > 0 {
		avgBg := min(bgSum/int64(totalBg), maxChannelValue)
		if avgBg < minPaperBrightness {
			return Analysis{}
		}
		whiteLevel = uint8(avgBg)
	}

	thresh := max(otsu, uint8(float64(whiteLevel)*paperThresholdFactor))

	if coloredRatio >= minStampColoredRatio && coloredSamples > 0 {
		rawAccent := [rgbChannels]uint8{
			uint8(sumR / int64(coloredSamples)),
			uint8(sumG / int64(coloredSamples)),
			uint8(sumB / int64(coloredSamples)),
		}

		return Analysis{
			IsScan:     true,
			Mode:       Mode2BitPal,
			Threshold:  thresh,
			AccentRGB:  boostInkColor(rawAccent),
			WhiteLevel: whiteLevel,
		}
	}

	return Analysis{
		IsScan:     true,
		Mode:       ModeBW1Bit,
		Threshold:  thresh,
		WhiteLevel: whiteLevel,
	}
}

// boostInkColor делает бледные чернила печати/подписи более насыщенными и читаемыми на белом фоне.
func boostInkColor(c [rgbChannels]uint8) [rgbChannels]uint8 {
	var out [rgbChannels]uint8
	for i := range rgbChannels {
		diff := maxChannelValue - int(c[i])
		val := max(maxChannelValue-diff*inkBoostMultiplier, minInkChannelValue)
		out[i] = uint8(val)
	}
	return out
}

// Encode выполняет пороговую обработку / палитризацию изображения и сжимает его в zlib (FlateDecode).
func Encode(img image.Image, analysis Analysis) (EncodeResult, error) {
	if img == nil || !analysis.IsScan {
		return EncodeResult{}, fmt.Errorf("scan: invalid image or non-scan analysis")
	}

	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	var raw []byte
	var bpc int
	var palette []byte

	switch analysis.Mode {
	case ModeBW1Bit:
		bpc = bitsPerComponent1Bit
		raw = pack1BitBW(img, analysis.Threshold)
	case Mode2BitPal:
		bpc = bitsPerComponent2Bit
		raw, palette = pack2BitIndexed(img, analysis.Threshold, analysis.AccentRGB)
	default:
		return EncodeResult{}, fmt.Errorf("scan: unsupported mode %d", analysis.Mode)
	}

	var compressed bytes.Buffer
	zw, err := zlib.NewWriterLevel(&compressed, zlib.BestCompression)
	if err != nil {
		return EncodeResult{}, fmt.Errorf("scan: zlib init failed: %w", err)
	}
	if _, err := zw.Write(raw); err != nil {
		_ = zw.Close()
		return EncodeResult{}, fmt.Errorf("scan: zlib write failed: %w", err)
	}
	if err := zw.Close(); err != nil {
		return EncodeResult{}, fmt.Errorf("scan: zlib close failed: %w", err)
	}

	return EncodeResult{
		Data:             compressed.Bytes(),
		Width:            w,
		Height:           h,
		BitsPerComponent: bpc,
		Palette:          palette,
	}, nil
}

// pack1BitBW упаковывает пиксели в 1-bit DeviceGray (0 = чёрный, 1 = белый) с выравниванием строк по байту.
func pack1BitBW(img image.Image, thresh uint8) []byte {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	rowBytes := (w + pixelsPerByte1Bit - 1) / pixelsPerByte1Bit
	out := make([]byte, rowBytes*h)

	for y := range h {
		rowOffset := y * rowBytes
		for x := range w {
			r, g, b := rgb8(img.At(bounds.Min.X+x, bounds.Min.Y+y))
			if luminance(r, g, b) >= thresh {
				out[rowOffset+(x/pixelsPerByte1Bit)] |= 1 << (bitMask1Bit - uint(x&bitMask1Bit))
			}
		}
	}
	return out
}

// pack2BitIndexed упаковывает пиксели в 2-bit Indexed (4 индекса на байт, выравнивание строк по байту).
func pack2BitIndexed(img image.Image, thresh uint8, accent [rgbChannels]uint8) ([]byte, []byte) {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	rowBytes := (w + pixelsPerByte2Bit - 1) / pixelsPerByte2Bit
	out := make([]byte, rowBytes*h)

	palette := []byte{
		paletteWhiteLevel, paletteWhiteLevel, paletteWhiteLevel, // 0: белый фон
		paletteAntiAliasGray, paletteAntiAliasGray, paletteAntiAliasGray, // 1: тёмно-серый контур сглаживания
		paletteBlackText, paletteBlackText, paletteBlackText, // 2: чёрный текст
		accent[0], accent[1], accent[2], // 3: цвет печати/подписи
	}

	softLow := uint8(max(0, int(thresh)-softBandLowOffset))
	softHigh := uint8(min(maxChannelValue, int(thresh)+softBandHighOffset))

	for y := range h {
		rowOffset := y * rowBytes
		for x := range w {
			r, g, b := rgb8(img.At(bounds.Min.X+x, bounds.Min.Y+y))
			maxC := max(r, max(g, b))
			minC := min(r, min(g, b))
			sat := int(maxC) - int(minC)
			lum := luminance(r, g, b)

			var idx uint8
			switch {
			case sat > packColorSatThreshold && maxC > colorMaxChannelThreshold && lum < packColorMaxLum:
				idx = 3 // цветной акцент
			case lum >= softHigh:
				idx = 0 // белый фон
			case lum >= softLow:
				idx = 1 // серый контур
			default:
				idx = 2 // чёрный текст
			}

			shift := uint(maxBitShift2Bit - (x&bitMask2Bit)*bitsPerPixel2Bit)
			out[rowOffset+(x/pixelsPerByte2Bit)] |= idx << shift
		}
	}

	return out, palette
}

func otsuThreshold(hist [histSize]int, total int) uint8 {
	var sumAll float64
	for i := range histSize {
		sumAll += float64(i * hist[i])
	}

	var sumB float64
	var wB int
	var maxVar float64
	bestThresh := uint8(defaultOtsuThreshold)

	for t := range histSize {
		wB += hist[t]
		if wB == 0 {
			continue
		}
		wF := total - wB
		if wF == 0 {
			break
		}

		sumB += float64(t * hist[t])
		mB := sumB / float64(wB)
		mF := (sumAll - sumB) / float64(wF)

		diff := mB - mF
		betweenVar := float64(wB) * float64(wF) * diff * diff
		if betweenVar > maxVar && !math.IsNaN(betweenVar) {
			maxVar = betweenVar
			bestThresh = uint8(t)
		}
	}

	return bestThresh
}

func rgb8(c color.Color) (uint8, uint8, uint8) {
	r, g, b, _ := c.RGBA()
	return uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)
}

func luminance(r, g, b uint8) uint8 {
	return uint8((lumWeightR*int(r) + lumWeightG*int(g) + lumWeightB*int(b) + lumRoundBias) / lumDivisor)
}
