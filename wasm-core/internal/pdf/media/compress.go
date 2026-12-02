package media

import (
	"bytes"
	"image"
	"image/jpeg"
	_ "image/png"

	"github.com/pdfcpu/pdfcpu/pkg/filter"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"golang.org/x/image/draw"
)

const (
	subtypeImage = "Image"

	keyWidth            = "Width"
	keyHeight           = "Height"
	keyBitsPerComponent = "BitsPerComponent"
	keyColorSpace       = "ColorSpace"
	keyFilter           = "Filter"
	keyDecodeParms      = "DecodeParms"
	keyDecode           = "Decode"
	keySMask            = "SMask"
	keyImageMask        = "ImageMask"
	keyChannelsCount    = "N"
	keyLength           = "Length"

	csDeviceRGB  = "DeviceRGB"
	csDeviceGray = "DeviceGray"
	csDeviceCMYK = "DeviceCMYK"
	csIndexed    = "Indexed"
	csICCBased   = "ICCBased"

	defaultBitsPerComponent = 8
	opaqueAlpha             = 255
)

type Options struct {
	MaxDim      int
	JPEGQuality int
	Enabled     bool
}

type Stats struct {
	TotalFound int
	Compressed int
	Resized    int
	SavedBytes int64
	Errors     int
}

func Compress(ctx *model.Context, opts Options) Stats {
	var stats Stats
	if !opts.Enabled {
		return stats
	}
	if ctx == nil {
		stats.Errors++
		return stats
	}

	for objNr, entry := range ctx.XRefTable.Table {
		if entry.Free || entry.Object == nil {
			continue
		}

		ref := *types.NewIndirectRef(objNr, generationOf(entry))
		sd, _, err := ctx.DereferenceStreamDict(ref)
		if err != nil || sd == nil || sd.Subtype() == nil || *sd.Subtype() != subtypeImage {
			continue
		}

		if shouldSkip(sd) {
			continue
		}

		stats.TotalFound++
		saved, resized, err := processStream(ctx, objNr, sd, opts)
		if err != nil {
			stats.Errors++
			continue
		}
		if saved > 0 {
			stats.Compressed++
			stats.SavedBytes += saved
			if resized {
				stats.Resized++
			}
		}
	}

	return stats
}

func generationOf(entry *model.XRefTableEntry) int {
	if entry != nil && entry.Generation != nil {
		return *entry.Generation
	}
	return 0
}

func shouldSkip(sd *types.StreamDict) bool {
	if _, hasSMask := sd.Find(keySMask); hasSMask {
		return true
	}
	if im, found := sd.Find(keyImageMask); found {
		if b, ok := im.(types.Boolean); ok && bool(b) {
			return true
		}
	}
	return false
}

func processStream(ctx *model.Context, objNr int, sd *types.StreamDict, opts Options) (savedBytes int64, wasResized bool, err error) {
	if err := sd.Decode(); err != nil {
		return 0, false, wrapImageError(ErrDecodeStream, objNr, err)
	}

	var img image.Image
	decoded, _, err := image.Decode(bytes.NewReader(sd.Content))
	if err == nil {
		if cmykImg, ok := decoded.(*image.CMYK); ok {
			img = convertCMYKToRGBA(cmykImg, hasInvertedDecode(sd))
		} else {
			img = decoded
		}
	} else {
		var rawErr error
		img, rawErr = decodeRawStream(ctx, objNr, sd)
		if rawErr != nil {
			return 0, false, rawErr
		}
	}

	if img == nil {
		return 0, false, wrapImageError(ErrUnsupportedColorSpace, objNr, nil)
	}

	origBounds := img.Bounds()
	resized := resizeProportional(img, opts.MaxDim)
	newBounds := resized.Bounds()
	wasResized = newBounds.Dx() < origBounds.Dx() || newBounds.Dy() < origBounds.Dy()

	var jpegBuf bytes.Buffer
	if err := jpeg.Encode(&jpegBuf, resized, &jpeg.Options{Quality: opts.JPEGQuality}); err != nil {
		return 0, false, wrapImageError(ErrEncodeJPEG, objNr, err)
	}

	origLen := int64(len(sd.Raw))
	newLen := int64(jpegBuf.Len())
	if origLen > 0 && newLen >= origLen {
		return 0, false, nil
	}

	rawBytes := jpegBuf.Bytes()
	sd.Raw = rawBytes
	sd.Content = nil
	sd.StreamOffset = 0
	sd.StreamLengthObjNr = nil
	sd.FilterPipeline = nil
	streamLen := int64(len(rawBytes))
	sd.StreamLength = &streamLen
	sd.InsertInt(keyLength, len(rawBytes))

	sd.InsertInt(keyWidth, newBounds.Dx())
	sd.InsertInt(keyHeight, newBounds.Dy())
	sd.InsertInt(keyBitsPerComponent, defaultBitsPerComponent)
	sd.InsertName(keyColorSpace, csDeviceRGB)
	sd.InsertName(keyFilter, filter.DCT)
	sd.Delete(keyDecodeParms)
	sd.Delete(keyDecode)

	if entry, ok := ctx.XRefTable.Table[objNr]; ok && entry != nil {
		entry.Object = *sd
	}

	if origLen > 0 {
		return origLen - newLen, wasResized, nil
	}
	return 0, wasResized, nil
}

func resizeProportional(src image.Image, maxDim int) image.Image {
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if maxDim <= 0 || (w <= maxDim && h <= maxDim) {
		return src
	}

	var newW, newH int
	if w > h {
		newW = maxDim
		newH = max(1, int(float64(h)*(float64(maxDim)/float64(w))))
	} else {
		newH = maxDim
		newW = max(1, int(float64(w)*(float64(maxDim)/float64(h))))
	}

	dst := image.NewRGBA(image.Rect(0, 0, newW, newH))
	draw.BiLinear.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)
	return dst
}
