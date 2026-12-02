package media

import (
	"image"
	"image/color"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

const (
	channelsGray = 1
	channelsRGB  = 3
	channelsCMYK = 4
)

func decodeRawStream(ctx *model.Context, objNr int, sd *types.StreamDict) (image.Image, error) {
	wObj, okW := sd.Find(keyWidth)
	hObj, okH := sd.Find(keyHeight)
	bpcObj, okBpc := sd.Find(keyBitsPerComponent)
	csObj, okCs := sd.Find(keyColorSpace)
	if !okW || !okH || !okBpc || !okCs {
		return nil, wrapImageError(ErrCorruptedImageData, objNr, nil)
	}

	w, ok1 := wObj.(types.Integer)
	h, ok2 := hObj.(types.Integer)
	bpc, ok3 := bpcObj.(types.Integer)
	if !ok1 || !ok2 || !ok3 {
		return nil, wrapImageError(ErrCorruptedImageData, objNr, nil)
	}

	width, height, bits := int(w), int(h), int(bpc)

	resolvedCS, err := ctx.Dereference(csObj)
	if err != nil {
		return nil, wrapImageError(ErrUnsupportedColorSpace, objNr, err)
	}

	if csArr, ok := resolvedCS.(types.Array); ok && len(csArr) >= 4 {
		if name, ok := csArr[0].(types.Name); ok && string(name) == csIndexed {
			return decodeIndexed(ctx, objNr, sd.Content, csArr, width, height, bits)
		}
	}

	if bits != defaultBitsPerComponent {
		return nil, wrapImageError(ErrUnsupportedBitDepth, objNr, nil)
	}

	switch resolveBaseSpaceName(ctx, csObj) {
	case csDeviceRGB:
		return decodeRGB(objNr, sd.Content, width, height)
	case csDeviceGray:
		return decodeGray(objNr, sd.Content, width, height)
	case csDeviceCMYK:
		return decodeCMYK(objNr, sd, width, height)
	default:
		return nil, wrapImageError(ErrUnsupportedColorSpace, objNr, nil)
	}
}

func resolveBaseSpaceName(ctx *model.Context, obj types.Object) string {
	resolved, err := ctx.Dereference(obj)
	if err != nil {
		return ""
	}
	if name, ok := resolved.(types.Name); ok {
		return string(name)
	}
	if arr, ok := resolved.(types.Array); ok && len(arr) >= 2 {
		if name, ok := arr[0].(types.Name); ok && string(name) == csICCBased {
			iccStream, _, err := ctx.DereferenceStreamDict(arr[1])
			if err == nil && iccStream != nil {
				if nObj, ok := iccStream.Find(keyChannelsCount); ok {
					if n, ok := nObj.(types.Integer); ok {
						switch int(n) {
						case channelsGray:
							return csDeviceGray
						case channelsRGB:
							return csDeviceRGB
						case channelsCMYK:
							return csDeviceCMYK
						}
					}
				}
			}
		}
	}
	return ""
}

func decodeRGB(objNr int, raw []byte, width, height int) (image.Image, error) {
	if len(raw) < width*height*channelsRGB {
		return nil, wrapImageError(ErrCorruptedImageData, objNr, nil)
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	idx := 0
	for y := range height {
		for x := range width {
			off := y*img.Stride + x*4
			img.Pix[off] = raw[idx]
			img.Pix[off+1] = raw[idx+1]
			img.Pix[off+2] = raw[idx+2]
			img.Pix[off+3] = opaqueAlpha
			idx += channelsRGB
		}
	}
	return img, nil
}

func decodeGray(objNr int, raw []byte, width, height int) (image.Image, error) {
	if len(raw) < width*height*channelsGray {
		return nil, wrapImageError(ErrCorruptedImageData, objNr, nil)
	}
	img := image.NewGray(image.Rect(0, 0, width, height))
	copy(img.Pix, raw[:width*height])
	return img, nil
}

func decodeCMYK(objNr int, sd *types.StreamDict, width, height int) (image.Image, error) {
	raw := sd.Content
	if len(raw) < width*height*channelsCMYK {
		return nil, wrapImageError(ErrCorruptedImageData, objNr, nil)
	}
	inverted := hasInvertedDecode(sd)
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	idx := 0
	for y := range height {
		for x := range width {
			c, m, yVal, k := raw[idx], raw[idx+1], raw[idx+2], raw[idx+3]
			if inverted {
				c, m, yVal, k = 255-c, 255-m, 255-yVal, 255-k
			}
			r, g, b := color.CMYKToRGB(c, m, yVal, k)
			off := y*img.Stride + x*4
			img.Pix[off] = r
			img.Pix[off+1] = g
			img.Pix[off+2] = b
			img.Pix[off+3] = opaqueAlpha
			idx += channelsCMYK
		}
	}
	return img, nil
}

func convertCMYKToRGBA(src *image.CMYK, inverted bool) image.Image {
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			offSrc := y*src.Stride + x*4
			c, m, yVal, k := src.Pix[offSrc], src.Pix[offSrc+1], src.Pix[offSrc+2], src.Pix[offSrc+3]
			if inverted {
				c, m, yVal, k = 255-c, 255-m, 255-yVal, 255-k
			}
			r, g, b := color.CMYKToRGB(c, m, yVal, k)
			offDst := y*dst.Stride + x*4
			dst.Pix[offDst] = r
			dst.Pix[offDst+1] = g
			dst.Pix[offDst+2] = b
			dst.Pix[offDst+3] = opaqueAlpha
		}
	}
	return dst
}

func hasInvertedDecode(sd *types.StreamDict) bool {
	decObj, ok := sd.Find(keyDecode)
	if !ok {
		return false
	}
	arr, ok := decObj.(types.Array)
	if !ok || len(arr) < 2 {
		return false
	}
	if first, ok := arr[0].(types.Integer); ok && int(first) == 1 {
		return true
	}
	if first, ok := arr[0].(types.Float); ok && float64(first) == 1.0 {
		return true
	}
	return false
}
