package pipeline

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spance/mdf/internal/transform"
	"github.com/spance/mdf/internal/types"
)

type SVGRenderer struct{}

func (r *SVGRenderer) Render(ctx *types.Context, doc *transform.TypstDoc, output string) error {
	inputDir := doc.RootDir
	typstFile := doc.Source

	if doc.Style != "" {
		srcContent, err := os.ReadFile(typstFile)
		if err != nil {
			return err
		}
		combined := doc.Style + "\n" + string(srcContent)
		combinedPath := filepath.Join(inputDir, "combined.typ")
		if err := os.WriteFile(combinedPath, []byte(combined), 0644); err != nil {
			return err
		}
		typstFile = combinedPath
		ctx.AddTempFile(combinedPath)
	}

	cmd := exec.Command("typst", "compile", "--format", "svg", "--root", inputDir, typstFile, output)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
