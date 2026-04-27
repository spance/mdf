# AGENTS.md — Guidelines for Agentic Coding

This file provides guidelines for agents working in this repository.

## Project Overview

**mdf** is a Go CLI tool that converts Markdown to PDF/HTML/SVG using Typst as the rendering engine.

- **Module**: `github.com/spance/mdf`
- **Go Version**: 1.21+
- **Architecture**: Pipeline pattern (Preprocess → Transform → Render)

## Build & Test Commands

### Build
```bash
go build -o mdf .
```

### Run
```bash
./mdf [flags] <input.md>
```

### Single Test
```bash
go test ./...
go test ./internal/pipeline      # specific package
go test -v ./internal/...       # verbose output
go test -run TestName ./...     # run specific test
```

### Lint & Format
```bash
go fmt ./...                    # format code
go vet ./...                    # static analysis
go fmt -w .                     # write formatting changes
```

### Dependencies
```bash
go mod tidy                    # clean up dependencies
go mod download                # download dependencies
```

## Code Style Guidelines

### Imports
- Group imports: stdlib first, then third-party, then internal
- Use blank line between groups
- Standard: `go fmt` compliant

```go
import (
    "os"
    "path/filepath"
    "strings"

    "github.com/spance/mdf/internal/types"
)
```

### Naming Conventions

| Element | Convention | Example |
|---------|------------|---------|
| Packages | lowercase, short | `pipeline`, `preprocess` |
| Types | PascalCase | `Pipeline`, `TypstDoc` |
| Interfaces | PascalCase, often "-er" suffix | `Transformer`, `Renderer` |
| Functions | PascalCase (exported), camelCase (unexported) | `NewContext`, `processMermaid` |
| Constants | PascalCase | `FormatPDF`, `cmarkerTemplate` |
| Variables | camelCase | `inputFile`, `outputFormat` |
| Errors | `err` prefix | `err error` |

### Error Handling
- Return errors early, wrap with context using `fmt.Errorf("doing X: %w", err)`
- Use `%v` for error values in formatted strings
- Exit with `os.Exit(1)` only at main entry points

```go
if err != nil {
    return fmt.Errorf("reading file: %w", err)
}
```

### Context Usage
- All pipeline interfaces receive `*types.Context` as first parameter
- Supports context cancellation for long-running operations
- Use `select` with `ctx.Done()` for interruptible loops

```go
func (p *Processor) Process(ctx *types.Context, content []byte) ([]byte, error) {
    select {
    case <-ctx.Done():
        return nil, ctx.Err()
    default:
    }
    // ...
}
```

### Temporary Files
- Use `ctx.AddTempFile(path)` to register for cleanup
- Call `ctx.Cleanup()` in defer after pipeline completes
- Prefix temp files with `.mdf_` (e.g., `.mdf_input.md`)

### Interface Design
- Keep interfaces small (1-3 methods)
- Define interfaces where used, not where implemented
- Use struct embedding for composition

### Package Structure
```
internal/
├── pipeline/      # Pipeline orchestration, renderers (PDF/HTML/SVG), GitHub CSS
├── preprocess/   # Remote image download, Mermaid conversion
├── transform/    # Markdown → Typst via cmarker, font stacks, GitHub Typst style
├── render/       # Renderer interface definitions
├── tools/        # External tool detection (typst only)
└── types/        # Shared types (Context)
```

### Documentation
- No comments unless requested by user
- Export significant types and functions with clear names instead

### Flag/CLI Conventions
- Use standard `flag` package
- Short and long flags supported
- `-f` as alias for `-format`
- Provide `-version` flag

## Architecture Notes

### Pipeline Flow
```
Input (.md) → Preprocess → Transform → Render → Output
                   ↓            ↓          ↓
              Remote img    Typst IR    PDF/HTML/SVG
              Mermaid SVG
```

### Transform Stage
- Uses `@preview/cmarker:0.1.8` to parse Markdown at Typst compile time
- Uses `@preview/mitex:0.2.6` for LaTeX math rendering
- `h1-level: 0` keeps heading levels within HTML h1-h6 range
- Produces a `.mdf_wrap.typ` that cmarker renders inside Typst

### Render Stage
- **PDF/SVG**: Prepends GitHub-style Typst preamble (from `simpleGithubStyleRaw`) before compiling. The Typst `#set`/`#show` rules style headings, code blocks, tables, quotes, etc.
- **HTML**: Skips Typst style (to preserve semantic `<h1>`-`<h6>`, `<blockquote>`, etc.), then injects a `<style>` block with GitHub CSS directly into the HTML output. This avoids Typst's HTML export limitations breaking visual show rules.

### Font System
- Font stacks are selected at `init()` time based on `runtime.GOOS` (see `transform.go:selectFonts()`)
- Three platform profiles: macOS (Helvetica Neue/PingFang SC), Windows (Segoe UI/Microsoft YaHei), Linux (Noto Sans/WenQuanYi Micro Hei)
- Font stacks are injected into Typst style template via `strings.ReplaceAll` on `{{sans-fonts}}` / `{{mono-fonts}}` placeholders
- Avoids Typst warnings from listing unavailable fonts

### Typst Package Dependencies
- `@preview/cmarker:0.1.8` — Markdown parser (pulldown-cmark via WASM)
- `@preview/mitex:0.2.6` — LaTeX math rendering
- Typst auto-downloads these on first compile

### Dependencies
- **Runtime**: Zero third-party Go dependencies
- **Standard library only**: `bytes`, `compress/zlib`, `encoding/base64`, `net/http`, etc.
- **External tools**: `typst` only

## Known Limitations (Upstream)

These are limitations in Typst or its packages that cannot be fixed in mdf:

| Limitation | Source | Status |
|------------|--------|--------|
| HTML export is experimental and incomplete | Typst | Waiting for typst/typst#5512 |
| Math equations ignored in HTML export | Typst | Part of HTML export roadmap |
| `#line()` / thematic breaks ignored in HTML export | cmarker / Typst | Needs Typst HTML export maturity |
| SVG foreign objects may render incorrectly | Typst | typst/typst#1421 |
| Task lists (`- [x]`) cause cmarker panic | cmarker | Unreachable in cmarker source |
| Variable fonts render with wrong weight (e.g. Thin instead of Regular) | Typst | Typst doesn't support variable fonts; install static OTF instead |
