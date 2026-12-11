package media

import (
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

const (
	defaultBitsPerComponent = 8
	indexedMaxColorIndex    = 3
	indexedPaletteBytesLen  = 12
)

// replaceWithJPEG атомарно обновляет потоковый словарь изображения (StreamDict) и запись в XRefTable
// новыми сжатыми байтами JPEG, актуальными размерами, цветовым пространством (DeviceRGB или DeviceGray) и фильтром DCTDecode.
func replaceWithJPEG(
	xRefTable *model.XRefTable,
	objNr int,
	sd *types.StreamDict,
	jpegData []byte,
	width, height int,
	colorSpace string,
) {
	if colorSpace == "" {
		colorSpace = "DeviceRGB"
	}

	writeStreamBytes(xRefTable, objNr, sd, jpegData, width, height, colorSpace, "DCTDecode")
}

// replaceWithFlateGray атомарно обновляет потоковый словарь маски (SMask) сжатыми через zlib (FlateDecode)
// байтами в пространстве DeviceGray.
func replaceWithFlateGray(
	xRefTable *model.XRefTable,
	objNr int,
	sd *types.StreamDict,
	flateData []byte,
	width, height int,
) {
	writeStreamBytes(xRefTable, objNr, sd, flateData, width, height, "DeviceGray", "FlateDecode")
}

// writeStreamBytes записывает уже закодированные байты в StreamDict, гарантированно перезаписывая
// существующие ключи словаря (Filter, Length, ColorSpace и др.) и синхронизируя объект в XRefTable.
func writeStreamBytes(
	xRefTable *model.XRefTable,
	objNr int,
	sd *types.StreamDict,
	data []byte,
	width, height int,
	colorSpace string,
	filterName string,
) {
	sd.Raw = data
	sd.Content = nil
	sd.StreamOffset = 0
	sd.StreamLengthObjNr = nil
	sd.FilterPipeline = nil

	streamLen := int64(len(data))
	sd.StreamLength = &streamLen

	sd.Dict["Length"] = types.Integer(len(data))
	sd.Dict["Width"] = types.Integer(width)
	sd.Dict["Height"] = types.Integer(height)
	sd.Dict["BitsPerComponent"] = types.Integer(8)
	sd.Dict["ColorSpace"] = types.Name(colorSpace)
	sd.Dict["Filter"] = types.Name(filterName)

	delete(sd.Dict, "DecodeParms")
	delete(sd.Dict, "Decode")
	delete(sd.Dict, "ColorTransform")

	if entry, ok := xRefTable.Table[objNr]; ok && entry != nil {
		entry.Object = *sd
	}
}

// replaceWithScan атомарно обновляет потоковый словарь оптимизированного скана
// сжатыми через zlib (FlateDecode) байтами с произвольной глубиной цвета (1 или 2 бита)
// и цветовым пространством (DeviceGray или палитровый массив Indexed).
func replaceWithScan(
	xRefTable *model.XRefTable,
	objNr int,
	sd *types.StreamDict,
	scanData []byte,
	width, height, bpc int,
	cs types.Object,
	_ []byte,
) {
	sd.Raw = scanData
	sd.Content = nil
	sd.StreamOffset = 0
	sd.StreamLengthObjNr = nil
	sd.FilterPipeline = nil

	streamLen := int64(len(scanData))
	sd.StreamLength = &streamLen

	sd.Dict["Length"] = types.Integer(len(scanData))
	sd.Dict["Width"] = types.Integer(width)
	sd.Dict["Height"] = types.Integer(height)
	sd.Dict["BitsPerComponent"] = types.Integer(bpc)
	sd.Dict["ColorSpace"] = cs
	sd.Dict["Filter"] = types.Name("FlateDecode")

	delete(sd.Dict, "DecodeParms")
	delete(sd.Dict, "Decode")
	delete(sd.Dict, "ColorTransform")

	if entry, ok := xRefTable.Table[objNr]; ok && entry != nil {
		entry.Object = *sd
	}
}
