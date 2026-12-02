package media

import (
	"image"
	"image/color"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

func decodeIndexed(ctx *model.Context, objNr int, raw []byte, csArr types.Array, width, height, bits int) (image.Image, error) {
	if bits != 1 && bits != 2 && bits != 4 && bits != 8 {
		return nil, wrapImageError(ErrUnsupportedBitDepth, objNr, nil)
	}

	baseName := resolveBaseSpaceName(ctx, csArr[1])
	if baseName == "" {
		return nil, wrapImageError(ErrUnsupportedColorSpace, objNr, nil)
	}

	hivalObj, ok := csArr[2].(types.Integer)
	if !ok {
		return nil, wrapImageError(ErrCorruptedImageData, objNr, nil)
	}
	numColors := int(hivalObj) + 1

	lookupBytes := extractLookupTable(ctx, csArr[3])
	if len(lookupBytes) == 0 {
		return nil, wrapImageError(ErrCorruptedImageData, objNr, nil)
	}

	palette := buildRGBPalette(baseName, lookupBytes, numColors)
	if len(palette) == 0 {
		return nil, wrapImageError(ErrUnsupportedColorSpace, objNr, nil)
	}

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	mask := byte((1 << bits) - 1)
	rowBytes := (width*bits + 7) / 8
	if len(raw) < rowBytes*height {
		return nil, wrapImageError(ErrCorruptedImageData, objNr, nil)
	}

	for y := range height {
		rowStart := y * rowBytes
		for x := range width {
			bitOffset := x * bits
			byteIdx := rowStart + bitOffset/8
			shift := 8 - bits - (bitOffset % 8)
			colorIdx := int((raw[byteIdx] >> shift) & mask)

			c := color.RGBA{A: opaqueAlpha}
			if colorIdx < len(palette) {
				c = palette[colorIdx]
			}

			off := y*img.Stride + x*4
			img.Pix[off] = c.R
			img.Pix[off+1] = c.G
			img.Pix[off+2] = c.B
			img.Pix[off+3] = opaqueAlpha
		}
	}
	return img, nil
}

func extractLookupTable(ctx *model.Context, lookupObj types.Object) []byte {
	resolved, err := ctx.Dereference(lookupObj)
	if err != nil {
		return nil
	}

	switch v := resolved.(type) {
	case types.StreamDict:
		if err := v.Decode(); err == nil {
			return v.Content
		}
	case *types.StreamDict:
		if err := v.Decode(); err == nil {
			return v.Content
		}
	case types.StringLiteral:
		if b, err := types.Unescape(string(v)); err == nil {
			return b
		}
	case types.HexLiteral:
		if b, err := v.Bytes(); err == nil {
			return b
		}
	}
	return nil
}

func buildRGBPalette(baseSpace string, lookup []byte, count int) []color.RGBA {
	palette := make([]color.RGBA, count)
	switch baseSpace {
	case csDeviceRGB:
		for i := 0; i < count && i*channelsRGB+2 < len(lookup); i++ {
			palette[i] = color.RGBA{
				R: lookup[i*channelsRGB],
				G: lookup[i*channelsRGB+1],
				B: lookup[i*channelsRGB+2],
				A: opaqueAlpha,
			}
		}
	case csDeviceGray:
		for i := 0; i < count && i < len(lookup); i++ {
			g := lookup[i]
			palette[i] = color.RGBA{R: g, G: g, B: g, A: opaqueAlpha}
		}
	case csDeviceCMYK:
		for i := 0; i < count && i*channelsCMYK+3 < len(lookup); i++ {
			r, g, b := color.CMYKToRGB(
				lookup[i*channelsCMYK],
				lookup[i*channelsCMYK+1],
				lookup[i*channelsCMYK+2],
				lookup[i*channelsCMYK+3],
			)
			palette[i] = color.RGBA{R: r, G: g, B: b, A: opaqueAlpha}
		}
	default:
		return nil
	}
	return palette
}
