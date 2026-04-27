package render

import "github.com/spance/mdf/internal/transform"

type Renderer interface {
	Render(doc *transform.TypstDoc, output string) error
}

type Format string

const (
	FormatPDF  Format = "pdf"
	FormatHTML Format = "html"
	FormatSVG  Format = "svg"
)
