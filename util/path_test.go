package util

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestValidateMarkdownPath(t *testing.T) {
	tmpDir := t.TempDir()

	validFile := filepath.Join(tmpDir, "valid.md")
	if err := os.WriteFile(validFile, []byte("# test"), 0o644); err != nil {
		t.Fatal(err)
	}

	markdownExtFile := filepath.Join(tmpDir, "readme.markdown")
	if err := os.WriteFile(markdownExtFile, []byte("# readme"), 0o644); err != nil {
		t.Fatal(err)
	}

	dirAsFile := filepath.Join(tmpDir, "folder.md")
	if err := os.Mkdir(dirAsFile, 0o755); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		path     string
		wantPath string
		wantErr  error
	}{
		{
			name:    "empty path",
			path:    "",
			wantErr: ErrPathEmpty,
		},
		{
			name:    "whitespace only",
			path:    "   ",
			wantErr: ErrPathEmpty,
		},
		{
			name:    "relative path",
			path:    "foo.md",
			wantErr: ErrPathNotAbs,
		},
		{
			name:    "invalid extension",
			path:    filepath.Join(tmpDir, "file.txt"),
			wantErr: ErrInvalidExt,
		},
		{
			name:    "file not found",
			path:    filepath.Join(tmpDir, "missing.md"),
			wantErr: ErrFileNotFound,
		},
		{
			name:    "path is directory",
			path:    dirAsFile,
			wantErr: ErrPathIsDir,
		},
		{
			name:     "valid .md file",
			path:     validFile,
			wantPath: validFile,
		},
		{
			name:     "valid .markdown file",
			path:     markdownExtFile,
			wantPath: markdownExtFile,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotPath, err := ValidateMarkdownPath(tt.path)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ValidateMarkdownPath(%q) error = %v, want %v", tt.path, err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("ValidateMarkdownPath(%q) unexpected error: %v", tt.path, err)
			}
			if gotPath != tt.wantPath {
				t.Fatalf("ValidateMarkdownPath(%q) = %q, want %q", tt.path, gotPath, tt.wantPath)
			}
		})
	}
}
