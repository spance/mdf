package pipeline

import (
	"context"
	"os"
	"path/filepath"

	"github.com/spance/mdf/internal/transform"
	"github.com/spance/mdf/internal/types"
)

type OutputFormat string

const (
	FormatPDF  OutputFormat = "pdf"
	FormatHTML OutputFormat = "html"
	FormatSVG  OutputFormat = "svg"
)

type Pipeline struct {
	preprocessor Preprocessor
	transformer  Transformer
	renderer     Renderer
}

type Preprocessor interface {
	Process(ctx *types.Context, content []byte) ([]byte, error)
}

type Transformer interface {
	Transform(ctx *types.Context, content []byte) (*transform.TypstDoc, error)
}

type Renderer interface {
	Render(ctx *types.Context, doc *transform.TypstDoc, output string) error
}

func (p *Pipeline) Run(inputFile, outputFile string) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	absInput, err := filepath.Abs(inputFile)
	if err != nil {
		return err
	}
	workDir := filepath.Dir(absInput)

	tctx := types.NewContext(ctx, workDir)
	defer tctx.Cleanup()

	content, err := os.ReadFile(absInput)
	if err != nil {
		return err
	}

	processed, err := p.preprocessor.Process(tctx, content)
	if err != nil {
		return err
	}

	typstDoc, err := p.transformer.Transform(tctx, processed)
	if err != nil {
		return err
	}

	return p.renderer.Render(tctx, typstDoc, outputFile)
}
