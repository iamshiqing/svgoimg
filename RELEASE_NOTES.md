# svgoimg v0.1.0

First tagged release of the pure-Go SVG renderer and svg2img CLI.

## What's new

- Compound, grouped, descendant and child CSS selectors, with document-order and specificity fixes and case-sensitive IDs/classes.
- Stylesheet rules applied to gradient stops and common reusable shapes.
- Bounded SVG input, canvas and embedded raster image sizes; XML complexity checks and circular reference guards for use, clips, masks, markers and patterns.
- CLI version and resource-limit flags.
- MIT license, bilingual usage documentation, regression tests and fuzz smoke testing.

The public Decode/DecodeFile/EncodePNG APIs remain compatible. Default SVG input and output/embedded-image pixel limits are 16 MiB and 16,777,216 pixels respectively; callers may configure these limits in Options.

The library focuses on icon/UI SVGs; text, SVG filters, full CSS cascade (including !important), exact mask compositing and complete SVG spec parity remain out of scope for this release.

Install: go get github.com/iamshiqing/svgoimg@v0.1.0

CLI: go install github.com/iamshiqing/svgoimg/cmd/svg2img@v0.1.0

## 中文摘要

首个正式标签版本：增加复合、后代、子元素和分组 CSS 选择器；修复级联文档顺序与大小写；限制过大的 SVG、输出与内嵌图像，并防止 defs/use 在裁剪、蒙版、标记、图案中的循环引用。附带跨平台 svg2img 命令行程序。文本、滤镜及完整的 SVG/CSS 标准支持仍在后续路线图中。
