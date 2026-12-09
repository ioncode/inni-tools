package media

import (
	"fmt"
	"math"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// validateDecodeArray проверяет необязательный массив /Decode в словаре изображения.
// По спецификации PDF массив содержит пары [Dmin Dmax] для каждого цветового компонента.
// Если интервал инвертирован (Dmin > Dmax, например [1 0]), возвращается ErrInvertedDecodeArray,
// так как без учета инверсии изображение после пережатия станет негативом.
func validateDecodeArray(sd *types.StreamDict) error {
	if sd == nil {
		return nil
	}

	rawDecode, exists := sd.Dict["Decode"]
	if !exists || rawDecode == nil {
		return nil
	}

	arr, ok := rawDecode.(types.Array)
	if !ok {
		return fmt.Errorf("%w: Decode entry is not an array", ErrInvertedDecodeArray)
	}

	if len(arr) == 0 || len(arr)%2 != 0 {
		return fmt.Errorf("%w: unexpected Decode array length %d", ErrInvertedDecodeArray, len(arr))
	}

	for i := 0; i < len(arr); i += 2 {
		dMin, okMin := toFloat64(arr[i])
		dMax, okMax := toFloat64(arr[i+1])
		if !okMin || !okMax {
			return fmt.Errorf("%w: non-numeric value at index %d", ErrInvertedDecodeArray, i)
		}

		if math.IsNaN(dMin) || math.IsNaN(dMax) || dMin > dMax {
			return fmt.Errorf("%w: inverted range [%v %v] at component %d", ErrInvertedDecodeArray, dMin, dMax, i/2)
		}
	}

	return nil
}

// toFloat64 безопасно извлекает числовое значение из PDF-объектов types.Float и types.Integer.
func toFloat64(obj types.Object) (float64, bool) {
	switch v := obj.(type) {
	case types.Float:
		return v.Value(), true
	case types.Integer:
		return float64(v.Value()), true
	default:
		return 0, false
	}
}
