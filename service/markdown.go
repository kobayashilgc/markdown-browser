package service

import (
	"bytes"
	"os"

	"markdown-browser/util"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

var mdParser = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
)

func RenderMarkdown(absPath string) (string, error) {
	cleanPath, err := util.ValidateMarkdownPath(absPath)
	if err != nil {
		return "", err
	}

	source, err := os.ReadFile(cleanPath)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := mdParser.Convert(source, &buf); err != nil {
		return "", err
	}

	return buf.String(), nil
}
