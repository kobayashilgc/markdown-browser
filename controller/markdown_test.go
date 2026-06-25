package controller

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupMarkdownRouter(t *testing.T) *gin.Engine {
	t.Helper()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.LoadHTMLGlob(filepath.Join("..", "templates", "*.html"))
	r.GET("/view", ViewMarkdown)
	return r
}

func TestViewMarkdown_MissingPath(t *testing.T) {
	r := setupMarkdownRouter(t)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/view", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}
	if !strings.Contains(w.Body.String(), "缺少 path 参数") {
		t.Fatalf("body = %q, want missing path message", w.Body.String())
	}
}

func TestViewMarkdown_Success(t *testing.T) {
	samplePath, err := filepath.Abs(filepath.Join("..", "testdata", "sample.md"))
	if err != nil {
		t.Fatal(err)
	}

	r := setupMarkdownRouter(t)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/view?path="+samplePath, nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", w.Code, http.StatusOK, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "<h1>测试文档</h1>") {
		t.Fatalf("body missing rendered heading: %s", w.Body.String())
	}
}

func TestViewMarkdown_FileNotFound(t *testing.T) {
	missingPath, err := filepath.Abs(filepath.Join("..", "testdata", "missing.md"))
	if err != nil {
		t.Fatal(err)
	}

	r := setupMarkdownRouter(t)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/view?path="+missingPath, nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusNotFound)
	}
	if !strings.Contains(w.Body.String(), "文件不存在") {
		t.Fatalf("body = %q, want not found message", w.Body.String())
	}
}

func TestViewMarkdown_InvalidPath(t *testing.T) {
	r := setupMarkdownRouter(t)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/view?path=relative.md", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}
	if !strings.Contains(w.Body.String(), "path must be absolute") {
		t.Fatalf("body = %q, want absolute path error", w.Body.String())
	}
}
