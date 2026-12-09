package media

import (
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// replaceWithJPEG атомарно обновляет потоковый словарь изображения (StreamDict) и запись в XRefTable
// новыми сжатыми байтами JPEG, актуальными размерами, цветовым пространством DeviceRGB и фильтром DCTDecode.
func replaceWithJPEG(xRefTable *model.XRefTable, objNr int, sd *types.StreamDict, jpegData []byte, width, height int) {
	sd.Raw = jpegData
	sd.Content = nil
	sd.StreamOffset = 0
	sd.StreamLengthObjNr = nil

	streamLen := int64(len(jpegData))
	sd.StreamLength = &streamLen

	// Обновляем обязательные геометрические и цветовые характеристики потока.
	sd.Insert("Width", types.Integer(width))
	sd.Insert("Height", types.Integer(height))
	sd.Insert("ColorSpace", types.Name("DeviceRGB"))
	sd.Insert("BitsPerComponent", types.Integer(8))
	sd.Insert("Length", types.Integer(len(jpegData)))

	// Устанавливаем единственный фильтр DCTDecode и удаляем устаревшие параметры старых фильтров и палитр.
	sd.Insert("Filter", types.Name("DCTDecode"))
	sd.FilterPipeline = []types.PDFFilter{
		{Name: "DCTDecode"},
	}

	delete(sd.Dict, "DecodeParms")
	delete(sd.Dict, "Decode")
	delete(sd.Dict, "ColorTransform")

	// Записываем обновлённый StreamDict обратно в XRefTable.
	if entry, ok := xRefTable.Table[objNr]; ok && entry != nil {
		entry.Object = *sd
	}
}
