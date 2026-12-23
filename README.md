# svgoimg

[English](./README.md) | [简体中文](./README.zh-CN.md)

Pure-Go SVG renderer that converts SVG into Go `image.Image` with built-in `defs/use` and gradient support | 纯 Go SVG 渲染库，可将 SVG 转为 Go `image.Image`，并内建支持 `defs/use` 与渐变。

## Goals

- No dependency on third-party SVG conversion libraries.
- Practical support for most icon/UI SVG files and many illustration SVGs.
- Stable public API (`Decode`, `DecodeFile`, `EncodePNG`).
- Clear project layout, examples, and bilingual docs.

## Current Support

### Elements

- `svg`, `g`, `defs`, `symbol`, `use`
- `path`
- `rect` (including rounded corners `rx`/`ry`)
- `circle`, `ellipse`
- `line`, `polyline`, `polygon`
- `image` (data URI PNG/JPEG/GIF)
- `clipPath`, `mask` (basic geometry mask pipeline)
- `marker`, `pattern` (phase-3 baseline coverage)
- `linearGradient`, `radialGradient`, `stop`
- `style` (element, ID, class, compound and combinator selectors)

### Path commands

- `M/m`, `L/l`, `H/h`, `V/v`
- `C/c`, `S/s`
- `Q/q`, `T/t`
- `A/a`
- `Z/z`

### Styling

- `fill`, `stroke`, `stroke-width`
- `stroke-linecap`, `stroke-linejoin`, `stroke-miterlimit`
- `stroke-dasharray`, `stroke-dashoffset`
- `opacity`, `fill-opacity`, `stroke-opacity` (supports number and percent forms like `0.5` / `50%`)
- `fill-rule` (`nonzero`, `evenodd`)
- `transform` (`matrix`, `translate`, `scale`, `rotate`, `skewX`, `skewY`)
- `style="..."`
- marker references: `marker`, `marker-start`, `marker-mid`, `marker-end`
- clipping/masking references: `clip-path`, `mask`
- paint server reference: `fill="url(#id)"`, `stroke="url(#id)"`
- color formats: hex, `rgb(...)`, `rgba(...)`, `currentColor`, `transparent`, and common CSS/SVG named colors (for example `aliceblue`)

### CSS

- Element (e.g. `rect`), universal (`*`), class (`.btn`) and ID (`#logo`) selectors.
- Compound (`rect.btn.active`), grouped (`.a, .b`), descendant (`g.theme rect`) and direct-child (`g > rect`) selectors.
- Specificity and source order across style blocks; class/ID names are case-sensitive. Inline style declarations override normal stylesheet declarations.
- Stylesheet rules also apply to gradient stops and reusable pattern/marker/clip shapes. Attribute selectors, pseudo-classes, sibling combinators and `!important` are not supported.

### Gradients

- `linearGradient` and `radialGradient`
- `gradientUnits` (`objectBoundingBox`, `userSpaceOnUse`)
- `gradientTransform`
- `spreadMethod` (`pad`, `repeat`, `reflect`)
- gradient inheritance via `href` / `xlink:href`
- `stop-color`, `stop-opacity`, `offset`, inline `style`

### defs/use / clip / mask / marker / pattern

- Resolve reusable definitions by id.
- `use` supports `href`/`xlink:href`, `x`, `y`, `transform`.
- `symbol` + `viewBox` + `use width/height` basic mapping.
- Circular `use` references are guarded.
- `clipPath` references are resolved and applied per command.
- `mask` references are resolved with geometry-based alpha masking baseline.
- `marker` references are expanded at `start/mid/end`.
- `pattern` paint server supports user-space and object-bounding-box tile modes.

### Rendering options

- Output size (`Width`, `Height`)
- Fit mode (`contain`, `cover`, `stretch`)
- Optional background color
- Parse mode (`ignore`, `warn`, `strict`)
- Optional warning callback in warn mode: `Options.OnWarning func(error)`
- `MaxInputBytes` (default 16 MiB) and `MaxPixels` (default 16,777,216 per output canvas or embedded image); zero selects the default.
- XML tree depth, node count and reference expansion have fixed limits to guard against accidental excessive work. These are defense-in-depth checks, not a full sandbox for untrusted SVGs.

When using `ParseWarn`, non-fatal parse issues are reported through `OnWarning` and rendering continues.

## Not Supported Yet

- `text`
- Filters (`fe*`)
- Full CSS cascade/selectors/pseudo-classes
- Full `preserveAspectRatio` behavior for `symbol/use`
- Full SVG mask compositing model (current baseline is geometry masking)
- Advanced paint server/filter interactions and full spec parity

These are planned in incremental milestones.

## Installation

Requires Go 1.24.4 or newer. [Releases](https://github.com/iamshiqing/svgoimg/releases) include CLI archives and SHA-256 checksums.

```bash
go get github.com/iamshiqing/svgoimg@v0.1.0
```

## Quick Start

```go
package main

import (
	"image/color"
	"os"

	"github.com/iamshiqing/svgoimg"
)

func main() {
	img, err := svgoimg.DecodeFile("input.svg", &svgoimg.Options{
		Width:      1024,
		Height:     1024,
		Fit:        svgoimg.FitContain,
		Background: color.NRGBA{R: 255, G: 255, B: 255, A: 255},
	})
	if err != nil {
		panic(err)
	}

	out, err := os.Create("output.png")
	if err != nil {
		panic(err)
	}
	defer out.Close()

	if err := svgoimg.EncodePNG(out, img); err != nil {
		panic(err)
	}
}
```

## CLI Example

Install the versioned CLI:

```bash
go install github.com/iamshiqing/svgoimg/cmd/svg2img@v0.1.0
svg2img -version
```

The CLI supports `-max-pixels` and `-max-input-bytes` to configure resource limits.


```bash
go run ./cmd/svg2img -in examples/assets/sample.svg -out examples/assets/sample.png -w 640 -h 360 -fit contain
```

## defs/use + Gradient Example

```xml
<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg">
  <defs>
    <linearGradient id="g" x1="0%" y1="0%" x2="100%" y2="0%">
      <stop offset="0%" stop-color="#ff0000"/>
      <stop offset="100%" stop-color="#0000ff"/>
    </linearGradient>
    <symbol id="dot" viewBox="0 0 10 10">
      <circle cx="5" cy="5" r="5" fill="url(#g)"/>
    </symbol>
  </defs>
  <use href="#dot" x="10" y="10" width="30" height="30"/>
</svg>
```

## Testing and releases

```bash
go test -race ./...
go vet ./...
go test . -run '^$' -fuzz FuzzDecodeBounded -fuzztime 10s -parallel 2
```

CI runs tests on pushes and pull requests. A deliberate VERSION change on main triggers a tested GitHub release (including CLI archives); published version tags are never overwritten.

## Golden Test Assets

- Input SVG folder: `testdata/svg_inputs`
- Expected PNG folder: `testdata/png_outputs`

Run golden comparison:

```bash
go test ./... -run TestGoldenSVGCases
```

Run perceptual-threshold comparison (useful when tiny anti-alias differences are acceptable):

```bash
go test ./... -run TestGoldenSVGCases -golden-compare=perceptual -golden-pixel-delta=2 -golden-max-mae=0.15 -golden-max-diff-ratio=0.001 -golden-max-channel-delta=12
```

Regenerate expected PNG outputs:

```bash
go test ./... -run TestGoldenSVGCases -update-golden
```

Run decode benchmarks:

```bash
go test . -bench BenchmarkDecode -benchmem
```

## Project Layout

```text
.
|-- cmd/svg2img/              # example CLI
|-- examples/
|   |-- assets/               # sample SVG and generated PNG
|   `-- basic/                # minimal code sample
|-- internal/
|   |-- model/                # shared scene/path/style/gradient structures
|   |-- svg/                  # XML + style + transform + defs/use + gradient parsing
|   `-- raster/               # rasterizer (fill/stroke/alpha + gradient sampling)
|-- decode.go                 # public decoding/encoding APIs
|-- options.go                # public options & enums
`-- README.md / README.zh-CN.md
```

## API Overview

- `Decode(r io.Reader, opts *Options) (*image.NRGBA, error)`
- `DecodeBytes(data []byte, opts *Options) (*image.NRGBA, error)`
- `DecodeString(svg string, opts *Options) (*image.NRGBA, error)`
- `DecodeFile(path string, opts *Options) (*image.NRGBA, error)`
- `EncodePNG(w io.Writer, img image.Image) error`
- `WritePNG(w io.Writer, svgReader io.Reader, opts *Options) error`

## Roadmap

1. Expand `symbol/use` + `preserveAspectRatio` toward full spec behavior.
2. Upgrade mask pipeline from geometry baseline to full SVG compositing semantics.
3. Extend CSS support to attribute selectors, pseudo-classes, sibling combinators and !important.
4. Add `text` rendering support.
5. Add filter primitives (`fe*`) incrementally.
6. Expand parser/rasterizer fuzz coverage and larger benchmark suites.

## License

MIT. See [LICENSE](./LICENSE).
