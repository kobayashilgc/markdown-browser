package util

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrPathEmpty      = errors.New("path is empty")
	ErrPathNotAbs     = errors.New("path must be absolute")
	ErrInvalidExt     = errors.New("file must have .md or .markdown extension")
	ErrFileNotFound   = errors.New("file not found")
	ErrPathIsDir      = errors.New("path is a directory, not a file")
)

func ValidateMarkdownPath(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", ErrPathEmpty
	}

	cleanPath := filepath.Clean(path)
	if !filepath.IsAbs(cleanPath) {
		return "", ErrPathNotAbs
	}

	ext := strings.ToLower(filepath.Ext(cleanPath))
	if ext != ".md" && ext != ".markdown" {
		return "", ErrInvalidExt
	}

	info, err := os.Stat(cleanPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", ErrFileNotFound
		}
		return "", err
	}
	if info.IsDir() {
		return "", ErrPathIsDir
	}

	return cleanPath, nil
}
