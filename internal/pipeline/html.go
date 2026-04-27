package pipeline

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spance/mdf/internal/transform"
	"github.com/spance/mdf/internal/types"
)

type HTMLRenderer struct{}

func (r *HTMLRenderer) Render(ctx *types.Context, doc *transform.TypstDoc, output string) error {
	cmd := exec.Command("typst", "compile", "--features", "html", "--format", "html", "--root", doc.RootDir, doc.Source, output)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}

	return injectGithubCSS(output)
}

func injectGithubCSS(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	html := string(content)
	css := fmt.Sprintf("<style>\n%s\n</style>", githubCSS)

	if idx := strings.Index(html, "</head>"); idx != -1 {
		html = html[:idx] + css + "\n" + html[idx:]
	} else {
		html = css + html
	}

	return os.WriteFile(path, []byte(html), 0644)
}

const githubCSS = `body {
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "Noto Sans", Helvetica, Arial, sans-serif, "PingFang SC", "Microsoft YaHei";
  font-size: 16px;
  line-height: 1.5;
  color: #1f2328;
  background-color: #ffffff;
  max-width: 980px;
  margin: 0 auto;
  padding: 45px;
}

h1, h2, h3, h4, h5, h6 {
  font-weight: 600;
  line-height: 1.25;
  margin-top: 24px;
  margin-bottom: 16px;
}

h1 {
  font-size: 2em;
  padding-bottom: .3em;
  border-bottom: 1px solid #d1d9e0;
}

h2 {
  font-size: 1.5em;
  padding-bottom: .3em;
  border-bottom: 1px solid #d1d9e0;
}

h3 { font-size: 1.25em; }
h4 { font-size: 1em; }
h5 { font-size: 0.875em; }
h6 { font-size: 0.85em; color: #656d76; }

p { margin-top: 0; margin-bottom: 10px; }

a { color: #0969da; text-decoration: none; }
a:hover { text-decoration: underline; }

code {
  padding: 0.2em 0.4em;
  font-size: 85%;
  white-space: break-spaces;
  background-color: rgba(175,184,193,0.2);
  border-radius: 6px;
  font-family: ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, "Liberation Mono", monospace;
}

pre {
  padding: 16px;
  overflow: auto;
  font-size: 85%;
  line-height: 1.45;
  background-color: #f6f8fa;
  border-radius: 6px;
  margin-bottom: 16px;
}

pre code {
  padding: 0;
  font-size: 100%;
  background-color: transparent;
  border-radius: 0;
}

blockquote {
  padding: 0 1em;
  color: #656d76;
  border-left: 0.25em solid #d1d9e0;
  margin: 0 0 16px 0;
}

table {
  border-collapse: collapse;
  display: block;
  width: max-content;
  max-width: 100%;
  overflow: auto;
  margin-bottom: 16px;
}

th, td {
  padding: 6px 13px;
  border: 1px solid #d1d9e0;
}

th { font-weight: 600; background-color: #f6f8fa; }
tr:nth-child(even) td { background-color: #f6f8fa; }

ul, ol {
  padding-left: 2em;
  margin-top: 0;
  margin-bottom: 10px;
}

li + li { margin-top: 0.25em; }

hr {
  height: 0.25em;
  padding: 0;
  margin: 24px 0;
  background-color: #d1d9e0;
  border: 0;
}

img { max-width: 100%; box-sizing: content-box; }

mark { background-color: #fff8c5; }`
