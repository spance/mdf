package types

import (
	"context"
	"os"
	"sync"
)

type Context struct {
	context.Context
	WorkDir   string
	AssetsDir string
	tempFiles []string
	mu        sync.Mutex
}

func NewContext(ctx context.Context, workDir string) *Context {
	return &Context{
		Context: ctx,
		WorkDir: workDir,
	}
}

func (c *Context) AddTempFile(path string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tempFiles = append(c.tempFiles, path)
}

func (c *Context) Cleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, path := range c.tempFiles {
		os.Remove(path)
	}
}
