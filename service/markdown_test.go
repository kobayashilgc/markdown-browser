package service

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderMarkdown(t *testing.T) {
	samplePath, err := filepath.Abs(filepath.Join("..", "testdata", "sample.md"))
	if err != nil {
		t.Fatal(err)
	}

	html, err := RenderMarkdown(samplePath)
	if err != nil {
		t.Fatalf("RenderMarkdown(%q) error: %v", samplePath, err)
	}

	checks := []string{
		"<h1>测试文档</h1>",
		"<strong>Markdown</strong>",
		"<h2>功能列表</h2>",
		"<li>标题渲染</li>",
		"<pre><code class=\"language-go\">",
		"<blockquote>",
		"<table>",
	}
	for _, want := range checks {
		if !strings.Contains(html, want) {
			t.Errorf("RenderMarkdown output missing %q", want)
		}
	}
}

func TestRenderMarkdown_InvalidPath(t *testing.T) {
	_, err := RenderMarkdown("relative.md")
	if err == nil {
		t.Fatal("expected error for relative path")
	}
}

func TestRenderMarkdown_FileNotFound(t *testing.T) {
	absPath, err := filepath.Abs(filepath.Join("..", "testdata", "not-exists.md"))
	if err != nil {
		t.Fatal(err)
	}

	_, err = RenderMarkdown(absPath)
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}
