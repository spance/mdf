package transform

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spance/mdf/internal/types"
)
const cmarkerTemplate = `#import "@preview/cmarker:0.1.8"
#import "@preview/mitex:0.2.6": mitex
#cmarker.render(
  read("%s"),
  h1-level: 0,
  scope: (image: (source, alt: none, format: auto) => image(source, alt: alt, format: format)),
  math: mitex,
)
`

const simpleGithubStyleRaw = `#set page(margin: (x: 2.5cm, y: 2.5cm))
#set text(12pt, font: ({{sans-fonts}}))
#set par(justify: false, leading: 0.65em, first-line-indent: 0em)

#show heading.where(level: 1): it => {
  set text(size: 2em, weight: 600)
  block(above: 1.5em, below: 1em)[
    #it.body
    #v(4pt)
    #line(length: 100%, stroke: 1pt + rgb("#d1d9e0"))
  ]
}

#show heading.where(level: 2): it => {
  set text(size: 1.5em, weight: 600)
  block(above: 1.5em, below: 1em)[
    #it.body
    #v(4pt)
    #line(length: 100%, stroke: 1pt + rgb("#d1d9e0"))
  ]
}

#show heading.where(level: 3): it => {
  set text(size: 1.25em, weight: 600)
  block(above: 1.5em, below: 1em)[#it.body]
}

#show heading.where(level: 4): it => {
  set text(size: 1em, weight: 600)
  block(above: 1.5em, below: 1em)[#it.body]
}

#show heading.where(level: 5): it => {
  set text(size: 0.875em, weight: 600)
  block(above: 1.5em, below: 1em)[#it.body]
}

#show heading.where(level: 6): it => {
  set text(size: 0.85em, weight: 600, fill: rgb("#59636e"))
  block(above: 1.5em, below: 1em)[#it.body]
}

#show link: set text(fill: rgb("#0969da"))

#show raw.where(block: false): it => box(
  fill: rgb("#eff1f3"),
  outset: (x: 3pt, y: 2pt),
  radius: 6pt,
)[#set text(font: ({{mono-fonts}}), size: 0.85em); #it]

#show raw.where(block: true): it => block(
  fill: rgb("#f6f8fa"),
  width: 100%,
  inset: 1em,
  radius: 6pt,
)[#set text(font: ({{mono-fonts}}), size: 0.85em); #it]

#show quote: it => pad(
  left: 1em,
  block(
    width: 100%,
    stroke: (left: 0.25em + rgb("#d1d9e0")),
    inset: (left: 1em, rest: 0.5em)
  )[#set text(fill: rgb("#59636e")); #it]
)

#show table: it => block(
  width: 100%,
  stroke: 0.5pt + rgb("#d1d9e0"),
  inset: (x: 13pt, y: 6pt),
)[#it]
`

var simpleGithubStyle string

func init() {
	selectFonts()
	simpleGithubStyle = strings.ReplaceAll(
		strings.ReplaceAll(simpleGithubStyleRaw, "{{sans-fonts}}", sansFontStack),
		"{{mono-fonts}}", monoFontStack,
	)
}

type SimpleTransformer struct{}

func (t *SimpleTransformer) Transform(ctx *types.Context, content []byte) (*TypstDoc, error) {
	absWorkDir, err := filepath.Abs(ctx.WorkDir)
	if err != nil {
		return nil, fmt.Errorf("resolving work dir: %w", err)
	}

	mdFilename := ".mdf_input.md"
	mdPath := filepath.Join(absWorkDir, mdFilename)

	if err := os.WriteFile(mdPath, content, 0644); err != nil {
		return nil, fmt.Errorf("writing temp markdown: %w", err)
	}
	ctx.AddTempFile(mdPath)

	wrapTyp := filepath.Join(absWorkDir, ".mdf_wrap.typ")
	wrapContent := fmt.Sprintf(cmarkerTemplate, mdFilename)
	if err := os.WriteFile(wrapTyp, []byte(wrapContent), 0644); err != nil {
		return nil, fmt.Errorf("writing wrap.typ: %w", err)
	}
	ctx.AddTempFile(wrapTyp)

	return &TypstDoc{
		Source:  wrapTyp,
		Style:   simpleGithubStyle,
		RootDir: absWorkDir,
		Format:  "paged",
	}, nil
}
