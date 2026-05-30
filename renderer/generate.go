package renderer

import (
	"encoding/base64"
	"errors"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var (
	ErrUnsupportedFormat = errors.New("unsupported format")
	unsafeFilenameRe     = regexp.MustCompile(`[/\\:*?"<>|]`)
)

func Generate(text, filename, format string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "pdf":
		return GeneratePDF(text, filename)
	case "md":
		return GenerateMarkdown(text, filename)
	default:
		return "", ErrUnsupportedFormat
	}
}

func getAppURL() string {
	appURL := os.Getenv("APP_URL")
	if appURL == "" {
		return "http://localhost:3000"
	}
	return appURL
}

func getDownloadBaseURL() string {
	if publicURL := os.Getenv("PUBLIC_URL"); publicURL != "" {
		return publicURL
	}
	return getAppURL()
}

func createOutputName(filename, ext string) string {
	suffix := fmt.Sprintf("%d_%d", time.Now().UnixMilli(), rand.Int63n(1_000_000_000))
	if filename == "" {
		return suffix + ext
	}

	baseName := strings.TrimSuffix(filename, filepath.Ext(filename))
	safeName := unsafeFilenameRe.ReplaceAllString(baseName, "-")
	return safeName + "_" + suffix + ext
}

func createDownloadURL(outputName, filename, ext string) string {
	encoded := base64.StdEncoding.EncodeToString([]byte(outputName))
	if filename != "" {
		downloadFilename := filename
		if !strings.HasSuffix(strings.ToLower(downloadFilename), ext) {
			downloadFilename += ext
		}
		encoded += "?filename=" + url.QueryEscape(downloadFilename)
	}

	return getDownloadBaseURL() + "/download/" + encoded
}
