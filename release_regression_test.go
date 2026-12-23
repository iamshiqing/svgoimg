package svgoimg

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
	"testing"
)

func pixel(t *testing.T, xml string, x, y int) color.NRGBA {
	t.Helper()
	img, err := DecodeString(xml, &Options{ParseMode: ParseStrict})
	if err != nil {
		t.Fatal(err)
	}
	return img.NRGBAAt(x, y)
}

func TestCSSCompoundChildDescendantAndCase(t *testing.T) {
	xml := "<svg viewBox='0 0 40 10'><style>" +
		".btn {fill:red} g.theme rect.btn.hot {fill:blue} " +
		"g.theme > rect.btn {fill:green} #Logo {fill:yellow}" +
		"</style><g class='theme'>" +
		"<rect class='btn' width='10' height='10'/>" +
		"<g><rect class='btn hot' x='10' width='10' height='10'/></g>" +
		"<g><rect class='Btn' x='20' width='10' height='10' fill='red'/></g>" +
		"<rect id='logo' x='30' width='10' height='10' fill='red'/>" +
		"</g></svg>"
	if p := pixel(t, xml, 5, 5); p.G < 100 || p.R > 20 {
		t.Fatalf("direct child selector: %v", p)
	}
	if p := pixel(t, xml, 15, 5); p.B < 240 || p.R > 20 {
		t.Fatalf("compound descendant selector: %v", p)
	}
	if p := pixel(t, xml, 25, 5); p.R < 240 || p.B > 20 {
		t.Fatalf("case-sensitive class: %v", p)
	}
	if p := pixel(t, xml, 35, 5); p.R < 240 || p.G > 20 {
		t.Fatalf("case-sensitive ID: %v", p)
	}
}

func TestCSSStyleOrderAcrossBlocks(t *testing.T) {
	xml := "<svg viewBox='0 0 10 10'><style>.unused{fill:red}.same{fill:red}</style><style>.same{fill:blue}</style><rect class='same' width='10' height='10'/></svg>"
	if p := pixel(t, xml, 5, 5); p.B < 240 || p.R > 20 {
		t.Fatalf("later style block should win: %v", p)
	}
}

func TestCSSGroupedSelectorsAndGradientStops(t *testing.T) {
	xml := "<svg viewBox='0 0 10 10'><style>.a,.b{stop-color:blue}</style><defs><linearGradient id='g'><stop class='a' offset='0'/><stop class='b' offset='1'/></linearGradient></defs><rect width='10' height='10' fill='url(#g)'/></svg>"
	if p := pixel(t, xml, 5, 5); p.B < 240 || p.R > 20 {
		t.Fatalf("grouped gradient-stop rules: %v", p)
	}
}

func TestDecodeLimits(t *testing.T) {
	xml := "<svg viewBox='0 0 10 10'><rect width='10' height='10'/></svg>"
	for _, tc := range []struct {
		name    string
		xml     string
		options Options
	}{
		{"pixel limit", xml, Options{Width: 100, Height: 100, MaxPixels: 9999}},
		{"auto large dimensions", "<svg viewBox='0 0 10000000 10000000'/>", Options{}},
		{"integer overflow", xml, Options{Width: math.MaxInt, Height: math.MaxInt}},
		{"document limit", xml, Options{MaxInputBytes: int64(len(xml) - 1)}},
		{"negative input limit", xml, Options{MaxInputBytes: -1}},
		{"document root", "<html/>", Options{}},
		{"empty document", "", Options{}},
		{"depth limit", "<svg>" + strings.Repeat("<g>", 300) + strings.Repeat("</g>", 300) + "</svg>", Options{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := DecodeString(tc.xml, &tc.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
	if _, err := DecodeString(xml, &Options{MaxInputBytes: int64(len(xml)), MaxPixels: 100}); err != nil {
		t.Fatalf("exact limits should succeed: %v", err)
	}
}

func TestEmbeddedImagePixelLimit(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, 20, 20))); err != nil {
		t.Fatal(err)
	}
	xml := fmt.Sprintf("<svg viewBox='0 0 5 5'><image width='5' height='5' href='data:image/png;base64,%s'/></svg>", base64.StdEncoding.EncodeToString(b.Bytes()))
	if _, err := DecodeString(xml, &Options{MaxPixels: 100, ParseMode: ParseStrict}); err == nil || !strings.Contains(err.Error(), "embedded image exceeds pixel limit") {
		t.Fatalf("expected embedded raster limit, got %v", err)
	}
}

func TestCyclicReferencesReturnError(t *testing.T) {
	prefix := "<svg viewBox='0 0 10 10'><defs><g id='loop'><use href='#loop'/></g>"
	suffix := "</svg>"
	for _, tc := range []struct{ name, definition, target string }{
		{"use", "", "<use href='#loop'/>"},
		{"clip", "<clipPath id='c'><use href='#loop'/></clipPath>", "<rect width='10' height='10' clip-path='url(#c)'/>"},
		{"mask", "<mask id='m'><use href='#loop'/></mask>", "<rect width='10' height='10' mask='url(#m)'/>"},
		{"marker", "<marker id='m'><use href='#loop'/></marker>", "<line x1='1' y1='1' x2='8' y2='8' stroke='black' marker-end='url(#m)'/>"},
		{"pattern", "<pattern id='p' width='1' height='1'><use href='#loop'/></pattern>", "<rect width='10' height='10' fill='url(#p)'/>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			xml := prefix + tc.definition + "</defs>" + tc.target + suffix
			if _, err := DecodeString(xml, &Options{ParseMode: ParseStrict}); err == nil || !strings.Contains(err.Error(), "cycle") {
				t.Fatalf("expected reference cycle error; got %v", err)
			}
		})
	}
}

func FuzzDecodeBounded(f *testing.F) {
	for _, seed := range []string{
		"<svg viewBox='0 0 4 4'><rect width='4' height='4' fill='red'/></svg>",
		"<svg><path d='M0 0L1 1Z'/></svg>",
		"<svg><defs><g id='loop'><use href='#loop'/></g></defs><use href='#loop'/></svg>",
		"<svg viewBox='0 0 10 10'><style>g > .x{fill:red}</style><g><rect class='x' width='10' height='10'/></g></svg>",
		"<svg>",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, xml string) {
		if len(xml) > 4096 {
			t.Skip()
		}
		_, _ = DecodeString(xml, &Options{Width: 16, Height: 16, MaxPixels: 256, MaxInputBytes: 4096, ParseMode: ParseStrict})
	})
}
