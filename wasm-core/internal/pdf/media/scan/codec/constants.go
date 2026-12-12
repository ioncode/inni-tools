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

	// Значения базовых оттенков серого в 2-битной палитре.
	palWhite     = 255
	palDarkGray  = 145
	palLightGray = 170
	palBlack     = 0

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
	aaLowPad    = 22
	aaHighPad   = 44
	aaGrayHiPad = 44

	// Смещения байтов для группы из 4 пикселей в 32-битном буфере (RGBA / NRGBA).
	bytesPerRGBA = 4
	pxBytes1     = 4
	pxBytes2     = 8
	pxBytes3     = 12
	pxBytes4     = 16
)
