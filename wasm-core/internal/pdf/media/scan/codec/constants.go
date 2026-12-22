package codec

import "compress/zlib"

const (
	// Параметры 2-битной упаковки (4 пикселя на байт) и сдвиги для быстрой сборки байта.
	bitsTwoBit   = 2
	pxPerByte2   = 4
	maskTwoBit   = 3
	maxShift2    = 6
	shiftPx0     = 6
	shiftPx1     = 4
	shiftPx2     = 2
	shiftPx3     = 0
	pxOffset1    = 1
	pxOffset2    = 2
	pxOffset3    = 3
	subShiftNone = 0
	subShiftHalf = 1

	// Уровень сжатия FlateDecode (оптимальный баланс скорости и размера для WASM).
	zlibCompressionLevel = zlib.DefaultCompression

	// Размер предрасчитанной таблицы яркости (0..255) и границы.
	lumaTableSize = 256
	minLumaVal    = 0
	minLumaSpan   = 1

	// Значения базовых оттенков серого в 2-битной палитре.
	palDarkGray  = 145
	palLightGray = 170

	// Индексы цветов в 2-битной палитре (0..3).
	idxWhite      uint8 = 0
	idxDarkGray   uint8 = 1
	idxBlack      uint8 = 2
	idxAccentGray uint8 = 3

	// Индексы цветовых каналов в RGB-массиве.
	chR = 0
	chG = 1
	chB = 2

	// Порог насыщенности при упаковке цветного акцента.
	packSatLimit = 14

	// Отступы от порога Отсу для сглаживания контуров.
	aaGrayHiPad = 44

	// Смещения байтов для группы из 4 пикселей в 32-битном буфере (RGBA / NRGBA).
	bytesPerRGBA = 4
	pxBytes1     = 4
	pxBytes2     = 8
	pxBytes3     = 12
	pxBytes4     = 16

	// Параметры 4-битной упаковки (2 пикселя на байт) и сдвиги нибблов.
	bitsFourBit  = 4
	pxPerByte4   = 2
	maskFourBit  = 1
	shiftHighNib = 4

	// Размеры и распределение слотов 4-битной палитры (16 цветов).
	paletteSize4Bit     = 16
	graySlotsWithAccent = 12 // Индексы 0..11 для шкалы серого при наличии акцента
	accentSlots4Bit     = 4  // Индексы 12..15 для 4 градаций насыщенности акцента
	idxAccentBase4      = 12 // Начальный индекс акцентного цвета в 4-битной палитре
	maxIndex4Bit        = 15

	// Реалистичный типографский чёрный и белый для палитр.
	palWhite = 255
	palBlack = 10

	// Уточнённые отступы от порога Отсу для 2-битного сглаживания (без ряби на плашках).
	aaLowPad     = 12
	aaHighPad    = 24
	paperSafePad = 10

	// Отступ от порога Отсу для чёрной точки в 4-битном режиме.
	blackCutPad4 = 8

	minSpan = 1
)
