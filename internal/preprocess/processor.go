package preprocess

import (
	"bytes"
	"compress/zlib"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/spance/mdf/internal/types"
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

type Processor struct{}

func (p *Processor) Process(ctx *types.Context, content []byte) ([]byte, error) {
	id := randomID()
	assetDir := filepath.Join(ctx.WorkDir, ".mdf_assets_"+id)
	if err := os.MkdirAll(assetDir, 0755); err != nil {
		return nil, fmt.Errorf("creating asset dir: %w", err)
	}
	ctx.AssetsDir = assetDir

	text := string(content)

	text, err := p.processMermaid(ctx, text, assetDir)
	if err != nil {
		return nil, err
	}

	text, err = p.processImages(ctx, text, assetDir)
	if err != nil {
		return nil, err
	}

	return []byte(text), nil
}

var mermaidRe = regexp.MustCompile("(?s)" + "```" + "mermaid[^\n]*\n(.*?)\n" + "```")

func (p *Processor) processMermaid(ctx *types.Context, text, assetDir string) (string, error) {
	counter := 0
	var lastErr error

	result := mermaidRe.ReplaceAllStringFunc(text, func(match string) string {
		if lastErr != nil {
			return match
		}

		select {
		case <-ctx.Done():
			lastErr = ctx.Err()
			return match
		default:
		}

		subs := mermaidRe.FindStringSubmatch(match)
		if len(subs) < 2 {
			return match
		}

		diagram := subs[1]
		encoded := krokiEncode(diagram)
		url := "https://kroki.io/mermaid/svg/" + encoded

		fmt.Printf("  Rendering mermaid diagram via kroki.io...\n")
		data, err := httpGet(url)
		if err != nil {
			lastErr = fmt.Errorf("fetching mermaid SVG from kroki.io: %w", err)
			return match
		}

		counter++
		filename := fmt.Sprintf("mermaid_%d.svg", counter)
		localPath := filepath.Join(assetDir, filename)
		if err := os.WriteFile(localPath, data, 0644); err != nil {
			lastErr = fmt.Errorf("saving mermaid SVG: %w", err)
			return match
		}
		ctx.AddTempFile(localPath)

		relPath := filepath.Base(assetDir) + "/" + filename
		return fmt.Sprintf("![mermaid diagram](%s)", relPath)
	})

	return result, lastErr
}

func krokiEncode(content string) string {
	var buf bytes.Buffer
	w, _ := zlib.NewWriterLevel(&buf, zlib.BestCompression)
	_, _ = w.Write([]byte(content))
	_ = w.Close()
	return base64.URLEncoding.EncodeToString(buf.Bytes())
}

var remoteImgRe = regexp.MustCompile(`!\[([^\]]*)\]\((https?://[^\s)]+)\)`)

func (p *Processor) processImages(ctx *types.Context, text, assetDir string) (string, error) {
	counter := 0
	var lastErr error

	result := remoteImgRe.ReplaceAllStringFunc(text, func(match string) string {
		if lastErr != nil {
			return match
		}

		select {
		case <-ctx.Done():
			lastErr = ctx.Err()
			return match
		default:
		}

		subs := remoteImgRe.FindStringSubmatch(match)
		if len(subs) < 3 {
			return match
		}
		alt := subs[1]
		url := subs[2]

		fmt.Printf("  Downloading image: %s\n", url)
		data, err := httpGet(url)
		if err != nil {
			lastErr = fmt.Errorf("downloading image %s: %w", url, err)
			return match
		}

		counter++
		ext := detectExt(url)
		filename := fmt.Sprintf("image_%d%s", counter, ext)
		localPath := filepath.Join(assetDir, filename)
		if err := os.WriteFile(localPath, data, 0644); err != nil {
			lastErr = fmt.Errorf("saving image: %w", err)
			return match
		}
		ctx.AddTempFile(localPath)

		relPath := filepath.Base(assetDir) + "/" + filename
		return fmt.Sprintf("![%s](%s)", alt, relPath)
	})

	return result, lastErr
}

func detectExt(url string) string {
	if idx := strings.IndexAny(url, "?#"); idx != -1 {
		url = url[:idx]
	}
	ext := strings.ToLower(filepath.Ext(url))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".svg", ".webp", ".bmp":
		return ext
	}
	return ".png"
}

func httpGet(url string) ([]byte, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d for %s", resp.StatusCode, url)
	}
	return io.ReadAll(resp.Body)
}

func randomID() string {
	b := make([]byte, 4)
	rand.Read(b)
	return hex.EncodeToString(b)
}
