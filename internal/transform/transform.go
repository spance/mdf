package transform

import (
	"runtime"

	"github.com/spance/mdf/internal/types"
)

type Transformer interface {
	Transform(ctx *types.Context, content []byte) (*TypstDoc, error)
}

type TypstDoc struct {
	Source  string
	Style   string
	RootDir string
	Format  string
}

var (
	sansFontStack string
	monoFontStack string
)

func selectFonts() {
	switch runtime.GOOS {
	case "darwin":
		sansFontStack = `"Helvetica Neue", "Tahoma", "PingFang SC"`
		monoFontStack = `"Menlo", "PingFang SC"`
	case "windows":
		sansFontStack = `"Segoe UI", "Tahoma", "Microsoft YaHei"`
		monoFontStack = `"Consolas", "Microsoft YaHei"`
	default:
		sansFontStack = `"Noto Sans", "DejaVu Sans", "WenQuanYi Micro Hei"`
		monoFontStack = `"DejaVu Sans Mono", "WenQuanYi Micro Hei Mono"`
	}
}
