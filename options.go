package svgoimg

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/iamshiqing/svgoimg/internal/raster"
	"github.com/iamshiqing/svgoimg/internal/svg"
)

type FitMode uint8

const (
	// FitContain keeps aspect ratio and fully fits inside target size.
	FitContain FitMode = iota
	// FitCover keeps aspect ratio and fully covers target size (may crop).
	FitCover
	// FitStretch stretches to target size and may distort aspect ratio.
	FitStretch
)

func (m FitMode) String() string {
	switch m {
	case FitContain:
		return "contain"
	case FitCover:
		return "cover"
	case FitStretch:
		return "stretch"
	default:
		return "contain"
	}
}

func ParseFitMode(raw string) (FitMode, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "contain":
		return FitContain, nil
	case "cover":
		return FitCover, nil
	case "stretch":
		return FitStretch, nil
	default:
		return FitContain, fmt.Errorf("unknown fit mode %q", raw)
	}
}

type ParseMode uint8

const (
	ParseIgnore ParseMode = iota
	ParseWarn
	ParseStrict
)

type Options struct {
	Width          int
	Height         int
	Fit            FitMode
	Background     color.Color
	ParseMode      ParseMode
	OnWarning      func(error)
	CurveTolerance float64
	// MaxPixels limits the output canvas and each embedded raster image.
	// Zero uses DefaultMaxPixels.
	MaxPixels uint64
	// MaxInputBytes limits the size of the SVG document. Zero uses
	// DefaultMaxInputBytes.
	MaxInputBytes int64
}

const DefaultMaxPixels uint64 = 16 * 1024 * 1024
const DefaultMaxInputBytes int64 = 16 * 1024 * 1024

func (o Options) withDefaults() Options {
	if o.Fit > FitStretch {
		o.Fit = FitContain
	}
	if o.CurveTolerance <= 0 || math.IsNaN(o.CurveTolerance) || math.IsInf(o.CurveTolerance, 0) {
		o.CurveTolerance = 0.6
	}
	if o.MaxPixels == 0 {
		o.MaxPixels = DefaultMaxPixels
	}
	if o.MaxInputBytes == 0 {
		o.MaxInputBytes = DefaultMaxInputBytes
	}
	return o
}

func (o Options) toSVGOptions() svg.Options {
	return svg.Options{
		Mode:           svg.ParseMode(o.ParseMode),
		OnWarning:      o.OnWarning,
		CurveTolerance: o.CurveTolerance,
		MaxPixels:      o.MaxPixels,
	}
}

func (o Options) toRasterOptions() raster.Options {
	return raster.Options{
		Width:      o.Width,
		Height:     o.Height,
		Fit:        raster.FitMode(o.Fit),
		Background: o.Background,
		MaxPixels:  o.MaxPixels,
	}
}
