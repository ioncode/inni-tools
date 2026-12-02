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

	balancedMaxDim      = 1600
	balancedJPEGQuality = 65

	maxModeMaxDim      = 1000
	maxModeJPEGQuality = 38
)

type ModeProfile struct {
	Document document.Options
	Fonts    fonts.Options
	Media    media.Options
}

func getProfile(mode string) ModeProfile {
	switch mode {
	case ModeLight:
		return ModeProfile{
			Document: document.Options{RemoveThumbnails: true},
			Fonts:    fonts.Options{RecompressStreams: false},
			Media:    media.Options{Enabled: false},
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
				MaxDim:      maxModeMaxDim,
				JPEGQuality: maxModeJPEGQuality,
				Enabled:     true,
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
				MaxDim:      balancedMaxDim,
				JPEGQuality: balancedJPEGQuality,
				Enabled:     true,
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
	conf.OptimizeDuplicateContentStreams = mode == ModeMax
	conf.WriteObjectStream = !isLight
	conf.WriteXRefStream = !isLight

	return conf, nil
}
