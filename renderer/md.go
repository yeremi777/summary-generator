package renderer

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

func GenerateMarkdown(text, filename string) (string, error) {
	var mdBuf bytes.Buffer
	if _, err := mdBuf.WriteString(text); err != nil {
		return "", fmt.Errorf("write markdown buffer: %w", err)
	}

	uploadsDir, err := ensureUploadsDir()
	if err != nil {
		return "", err
	}

	outputName := createOutputName(filename, ".md")
	outputPath := filepath.Join(uploadsDir, outputName)
	if err := os.WriteFile(outputPath, mdBuf.Bytes(), 0644); err != nil {
		return "", fmt.Errorf("write markdown file: %w", err)
	}

	return createDownloadURL(outputName, filename, ".md"), nil
}
