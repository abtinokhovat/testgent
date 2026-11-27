package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"

	openai "github.com/sashabaranov/go-openai"
)

type ReadFile struct {
	Root *os.Root
}

func (ReadFile) Definition() openai.FunctionDefinition {
	return definition("read_file", "Read a UTF-8 text file. Paths are relative to the data directory.", `{
		"type": "object",
		"properties": {"path": {"type": "string"}},
		"required": ["path"],
		"additionalProperties": false
	}`)
}

func (tool ReadFile) Run(_ context.Context, arguments string) (string, error) {
	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(arguments), &args); err != nil {
		return "", fmt.Errorf("invalid file arguments: %w", err)
	}

	const maxFileSize = 16 * 1024
	if !filepath.IsLocal(args.Path) {
		return "", fmt.Errorf("provide a relative path inside data/")
	}
	info, err := tool.Root.Stat(args.Path)
	if err != nil {
		return "", fmt.Errorf("cannot access file inside data/: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("path must point to a regular file")
	}
	file, err := tool.Root.Open(args.Path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxFileSize+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxFileSize || !utf8.Valid(data) {
		return "", fmt.Errorf("file must contain UTF-8 text and be at most 16 KiB")
	}
	return string(data), nil
}
