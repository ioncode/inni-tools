package main

import (
	"github.com/ioncode/inni-tools/internal/pdf/document"
	"github.com/ioncode/inni-tools/internal/pdf/fonts"
	"github.com/ioncode/inni-tools/internal/pdf/media"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

const (
	ModeLight    = "light"
	ModeBalanced = "balanced"
	ModeMax      = "max"

	balancedMaxDim      = 1400
	balancedJPEGQuality = 52

	maxModeMaxDim      = 1000
	maxModeJPEGQuality = 38
)

// ModeProfile описывает набор правил оптимизации для конкретного пресета.
type ModeProfile struct {
	Document document.Options
	Fonts    fonts.Options
	Media    media.Options
}

func getProfile(mode string) ModeProfile {
	switch mode {
	case ModeLight:
		return ModeProfile{
			Document: document.Options{
				RemoveThumbnails:  true,
				RemoveMetadata:    true,
				RecompressStreams: true,
			},
			Fonts: fonts.Options{RecompressStreams: true},
			Media: media.Options{Enabled: false},
		}
	case ModeMax:
		return ModeProfile{
			Document: document.Options{
				RemoveThumbnails:  true,
				RemoveMetadata:    true,
				RemoveAttachments: true,
				RemovePrivateData: true,
				RecompressStreams: true,
			},
			Fonts: fonts.Options{RecompressStreams: true},
			Media: media.Options{
				MaxDim:              maxModeMaxDim,
				JPEGQuality:         maxModeJPEGQuality,
				Enabled:             true,
				OptimizeScans:       true,
				ScanBestCompression: true,
			},
		}
	default:
		return ModeProfile{
			Document: document.Options{
				RemoveThumbnails:  true,
				RemoveMetadata:    true,
				RemovePrivateData: true,
				RecompressStreams: true,
			},
			Fonts: fonts.Options{RecompressStreams: true},
			Media: media.Options{
				MaxDim:        balancedMaxDim,
				JPEGQuality:   balancedJPEGQuality,
				Enabled:       true,
				OptimizeScans: true,
			},
		}
	}
}

func configureByMode(mode string) (*model.Configuration, error) {
	conf, err := api.LoadConfiguration(api.ConfigurationOptions{
		Mode: api.ConfigurationModeStateless,
	})
	if err != nil {
		return nil, err
	}

	isLight := mode == ModeLight

	conf.ValidationMode = model.ValidationRelaxed
	conf.Optimize = true
	conf.OptimizeResourceDicts = !isLight
	conf.OptimizeDuplicateContentStreams = true
	conf.WriteObjectStream = !isLight
	conf.WriteXRefStream = !isLight

	return conf, nil
}
