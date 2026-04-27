[English](./README.md) | [中文](./README_CN.md)

# mdf

A Go CLI that converts Markdown to **PDF / HTML / SVG** with GitHub-style rendering, powered by [Typst](https://typst.app).

**Zero Go dependencies. One external tool (`typst`).**

```bash
./mdf README.md              # → README.pdf
./mdf -f html README.md      # → README.html
./mdf -o out.svg README.md   # → out.svg
```

## Features

- **GitHub-flavored styling** — headings, code blocks, tables, blockquotes, links match GitHub's visual spec
- **LaTeX math** — inline and display equations via mitex (`$E=mc^2$`, `$$...$$`)
- **Mermaid diagrams** — auto-converted to SVG via kroki.io
- **Remote images** — auto-downloaded and localized
- **CJK support** — platform-adaptive font stacks for Chinese, Japanese, Korean
- **Cross-platform** — macOS, Windows, Linux; fonts auto-selected per OS

## Install

```bash
go build -o mdf .
```

Requires [typst](https://github.com/typst/typst#installation) in `$PATH`.
Typst packages (`cmarker`, `mitex`) are auto-downloaded on first compile.

## Usage

```
mdf [flags] <input.md>

  -o <path>      Output file (format inferred from extension)
  -f, -format    Output format: pdf (default), html, svg
  -version       Show version
```

## Supported Markdown

Headings, paragraphs, **bold**, *italic*, ~~strikethrough~~, `inline code`, fenced code blocks with syntax highlighting, links, images, blockquotes, ordered/unordered lists, pipe tables, footnotes, math equations, horizontal rules, emoji.

## Known Limitations

Upstream issues — cannot be fixed in mdf:

| Issue | Source |
|-------|--------|
| HTML export is experimental | [typst/typst#5512](https://github.com/typst/typst/issues/5512) |
| Math equations ignored in HTML output | Typst HTML export roadmap |
| Horizontal rules (`---`) ignored in HTML output | cmarker `#line()` not supported |
| Mermaid SVGs with foreign objects may render incorrectly | [typst/typst#1421](https://github.com/typst/typst/issues/1421) |
| Task lists (`- [x]`) cause cmarker panic | cmarker `unreachable` |
| Variable fonts render with wrong weight | Typst; install static OTF instead |

## License

MIT
