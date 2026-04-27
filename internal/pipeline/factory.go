package pipeline

import (
	"path/filepath"
	"strings"

	"github.com/spance/mdf/internal/preprocess"
	"github.com/spance/mdf/internal/render"
	"github.com/spance/mdf/internal/transform"
)

type Config struct {
	OutputFormat render.Format
}

func New(cfg Config) *Pipeline {
	var renderer Renderer
	switch cfg.OutputFormat {
	case render.FormatHTML:
		renderer = &HTMLRenderer{}
	case render.FormatSVG:
		renderer = &SVGRenderer{}
	default:
		renderer = &PDFRenderer{}
	}

	return &Pipeline{
		preprocessor: &preprocess.Processor{},
		transformer:  &transform.SimpleTransformer{},
		renderer:     renderer,
	}
}

func InferFormat(filename string) render.Format {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".pdf":
		return render.FormatPDF
	case ".html", ".htm":
		return render.FormatHTML
	case ".svg":
		return render.FormatSVG
	default:
		return render.FormatPDF
	}
}
