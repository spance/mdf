package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spance/mdf/internal/pipeline"
	"github.com/spance/mdf/internal/render"
	"github.com/spance/mdf/internal/tools"
)

var (
	version = "dev"
)

type formatFlag struct {
	value *string
}

func (f *formatFlag) Set(s string) error {
	*f.value = s
	return nil
}

func (f *formatFlag) String() string {
	if f.value == nil {
		return ""
	}
	return *f.value
}

func main() {
	output := flag.String("o", "", "Output path (auto-detected from extension if omitted)")
	format := flag.String("format", "", "Output format: pdf, html, svg (auto-detected from output path)")
	flag.Var(&formatFlag{value: format}, "f", "Shorthand for -format")
	showVersion := flag.Bool("version", false, "Show version information")
	flag.Usage = usage
	flag.Parse()

	if *showVersion {
		fmt.Printf("mdf %s\n", version)
		return
	}

	args := flag.Args()
	if len(args) < 1 {
		flag.Usage()
		os.Exit(1)
	}

	inputFile := args[0]

	outputFile, outputFormat, err := resolveOutput(inputFile, *output, *format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := tools.Ensure("typst"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	cfg := pipeline.Config{
		OutputFormat: render.Format(outputFormat),
	}
	p := pipeline.New(cfg)

	fmt.Printf("Processing %s ...\n", inputFile)
	if err := p.Run(inputFile, outputFile); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Done: %s\n", outputFile)
}

func resolveOutput(inputFile, outputFlag, formatFlag string) (outputFile, format string, err error) {
	inputAbs, err := filepath.Abs(inputFile)
	if err != nil {
		return "", "", fmt.Errorf("cannot resolve input path: %w", err)
	}
	if _, err := os.Stat(inputAbs); os.IsNotExist(err) {
		return "", "", fmt.Errorf("input file not found: %s", inputAbs)
	}

	if outputFlag != "" {
		outputAbs, err := filepath.Abs(outputFlag)
		if err != nil {
			return "", "", fmt.Errorf("cannot resolve output path: %w", err)
		}
		format = resolveFormat(outputAbs, formatFlag)
		return outputAbs, format, nil
	}

	if formatFlag != "" {
		ext := "." + formatFlag
		outputFile = strings.TrimSuffix(inputAbs, filepath.Ext(inputAbs)) + ext
		format = formatFlag
		return outputFile, format, nil
	}

	outputFile = strings.TrimSuffix(inputAbs, filepath.Ext(inputAbs)) + ".pdf"
	return outputFile, "pdf", nil
}

func resolveFormat(outputFile, explicitFormat string) string {
	if explicitFormat != "" {
		return explicitFormat
	}
	ext := strings.ToLower(filepath.Ext(outputFile))
	switch ext {
	case ".html", ".htm":
		return "html"
	case ".svg":
		return "svg"
	default:
		return "pdf"
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `mdf — Markdown to PDF converter

Usage:
  mdf [flags] <input.md> [flags]

Options:
  -o <path>      Output file path
  -f, -format    Output format: pdf, html, svg (auto-detected from output path)
  -version       Show version information
  -h, -help     Show this help message

Output formats:
  pdf  — PDF document (default)
  html — HTML webpage (via typst --features html)
  svg  — SVG vector graphics

Examples:
  mdf README.md                    Convert to PDF (default)
  mdf -o out.pdf README.md         Convert to PDF with explicit output
  mdf -o out.html README.md        Convert to HTML
  mdf -f html README.md            Shorthand for -format html

Environment:
  TYPST_FEATURES=html             Enable HTML export feature
`)
	flag.PrintDefaults()
}
