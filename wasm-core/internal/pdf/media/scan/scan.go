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

// Analysis содержит результат классификации изображения и параметры пороговой обработки.
type Analysis struct {
	IsScan     bool
	Mode       Mode
	Threshold  uint8 // Порог яркости Отсу (0..255)
	AccentRGB  [3]uint8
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
	if w < 64 || h < 64 {
		return Analysis{}
	}

	// Прореживаем крупные изображения для мгновенного анализа в Wasm
	step := 1
	if maxSide := max(w, h); maxSide > 800 {
		step = maxSide / 800
	}

	var hist [256]int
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

			// Насыщенный пиксель, не являющийся тёмным шумом на чёрном тексте
			if sat > 45 && maxC > 50 {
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
	// Если цветных пикселей больше 18%, это фотография или полноцветная иллюстрация
	if coloredRatio > 0.18 {
		return Analysis{}
	}

	thresh := otsuThreshold(hist, totalSamples)

	// Оцениваем контраст и бимодальность вокруг порога Отсу
	var bgCount, fgCount, midCount int
	var bgSum int64
	lowBand := int(thresh) - 25
	highBand := int(thresh) + 25

	for l := 0; l < 256; l++ {
		c := hist[l]
		if l < lowBand {
			fgCount += c
		} else if l > highBand {
			bgCount += c
		} else {
			midCount += c
		}
		if l >= int(thresh) {
			bgSum += int64(l) * int64(c)
		}
	}

	bgRatio := float64(bgCount) / float64(totalSamples)
	fgRatio := float64(fgCount) / float64(totalSamples)
	midRatio := float64(midCount) / float64(totalSamples)

	// Скан должен иметь преобладающий светлый фон (>= 50%), заметный текст (>= 0.5%)
	// и мало полутонов в средней зоне (<= 22%)
	if bgRatio < 0.50 || fgRatio < 0.005 || midRatio > 0.22 {
		return Analysis{}
	}

	totalBg := totalSamples - fgCount
	whiteLevel := uint8(255)
	if totalBg > 0 {
		avgBg := bgSum / int64(totalBg)
		if avgBg < 175 {
			// Слишком тёмный общий фон — не рискуем пересветить фото
			return Analysis{}
		}
		if avgBg > 255 {
			avgBg = 255
		}
		whiteLevel = uint8(avgBg)
	}

	// Выбираем режим: если есть заметные цветные акценты (печать/подпись > 0.15%) -> 2-bit палитра
	if coloredRatio >= 0.0015 && coloredSamples > 0 {
		accent := [3]uint8{
			uint8(sumR / int64(coloredSamples)),
			uint8(sumG / int64(coloredSamples)),
			uint8(sumB / int64(coloredSamples)),
		}
		return Analysis{
			IsScan:     true,
			Mode:       Mode2BitPal,
			Threshold:  thresh,
			AccentRGB:  accent,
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
		bpc = 1
		raw = pack1BitBW(img, analysis.Threshold)
	case Mode2BitPal:
		bpc = 2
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
	rowBytes := (w + 7) / 8
	out := make([]byte, rowBytes*h)

	for y := 0; y < h; y++ {
		rowOffset := y * rowBytes
		for x := 0; x < w; x++ {
			r, g, b := rgb8(img.At(bounds.Min.X+x, bounds.Min.Y+y))
			if luminance(r, g, b) >= thresh {
				out[rowOffset+(x>>3)] |= 1 << (7 - uint(x&7))
			}
		}
	}
	return out
}

// pack2BitIndexed упаковывает пиксели в 2-bit Indexed (4 индекса на байт, выравнивание строк по байту).
// Индексы палитры: 0 = белый фон, 1 = тёмно-серый антиалиасинг, 2 = чёрный текст, 3 = цветной акцент (печать/подпись).
func pack2BitIndexed(img image.Image, thresh uint8, accent [3]uint8) ([]byte, []byte) {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	rowBytes := (w + 3) / 4
	out := make([]byte, rowBytes*h)

	// Палитра из 4 RGB-цветов (12 байт)
	palette := []byte{
		255, 255, 255, // 0: белый фон
		110, 110, 110, // 1: серый контур сглаживания
		15, 15, 15, // 2: чёрный текст
		accent[0], accent[1], accent[2], // 3: цвет печати/подписи
	}

	// Зона сглаживания вокруг порога Отсу для сохранения читаемости тонких шрифтов
	softLow := uint8(max(0, int(thresh)-22))
	softHigh := uint8(min(255, int(thresh)+12))

	for y := 0; y < h; y++ {
		rowOffset := y * rowBytes
		for x := 0; x < w; x++ {
			r, g, b := rgb8(img.At(bounds.Min.X+x, bounds.Min.Y+y))
			maxC := max(r, max(g, b))
			minC := min(r, min(g, b))
			sat := int(maxC) - int(minC)

			var idx uint8
			if sat > 40 && maxC > 50 {
				idx = 3 // цветной акцент
			} else {
				lum := luminance(r, g, b)
				switch {
				case lum >= softHigh:
					idx = 0 // белый фон
				case lum >= softLow:
					idx = 1 // серый контур
				default:
					idx = 2 // чёрный текст
				}
			}

			shift := uint(6 - (x&3)*2)
			out[rowOffset+(x>>2)] |= idx << shift
		}
	}

	return out, palette
}

func otsuThreshold(hist [256]int, total int) uint8 {
	var sumAll float64
	for i := 0; i < 256; i++ {
		sumAll += float64(i * hist[i])
	}

	var sumB float64
	var wB int
	var maxVar float64
	bestThresh := uint8(128)

	for t := 0; t < 256; t++ {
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
	return uint8((299*int(r) + 587*int(g) + 114*int(b) + 500) / 1000)
}
