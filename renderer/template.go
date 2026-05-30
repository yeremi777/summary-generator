package renderer

import (
	"bytes"
	"html/template"
	"os"
	"path/filepath"
)

// TemplateData maps to the EJS variables used in the original template:
//   appUrl  → .AppURL
//   value   → .Value  (safe HTML from markdown)
//   now     → .Now
type TemplateData struct {
	AppURL template.URL
	Value  template.HTML
	Now    string
}

func RenderTemplate(data TemplateData) (string, error) {
	tmplPath := filepath.Join("templates", "template.html")

	raw, err := os.ReadFile(tmplPath)
	if err != nil {
		return "", err
	}

	tmpl, err := template.New("template").Parse(string(raw))
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}
