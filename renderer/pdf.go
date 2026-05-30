package renderer

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/yuin/goldmark"
	goldmarkhtml "github.com/yuin/goldmark/renderer/html"
)

var (
	renderSem = make(chan struct{}, 5)
)

func GeneratePDF(text, filename string) (string, error) {
	// en-GB equivalent: "Wednesday, 30 April 2026"
	now := time.Now().Format("Monday, 02 January 2006")

	// marked with breaks:true equivalent
	md := goldmark.New(
		goldmark.WithRendererOptions(
			goldmarkhtml.WithHardWraps(),
			goldmarkhtml.WithUnsafe(),
		),
	)
	var mdBuf bytes.Buffer
	if err := md.Convert([]byte(text), &mdBuf); err != nil {
		return "", fmt.Errorf("markdown parse: %w", err)
	}

	appURL := getAppURL()
	htmlContent, err := RenderTemplate(TemplateData{
		AppURL: template.URL(appURL),
		Value:  template.HTML(mdBuf.String()),
		Now:    now,
	})
	if err != nil {
		return "", fmt.Errorf("render template: %w", err)
	}

	uploadsDir, err := ensureUploadsDir()
	if err != nil {
		return "", err
	}

	outputName := createOutputName(filename, ".pdf")
	outputPath := filepath.Join(uploadsDir, outputName)

	if err := renderPDF(htmlContent, appURL, outputPath); err != nil {
		return "", fmt.Errorf("render pdf: %w", err)
	}

	return createDownloadURL(outputName, filename, ".pdf"), nil
}

func ensureUploadsDir() (string, error) {
	uploadsDir := filepath.Join(".", "public", "uploads")
	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		return "", fmt.Errorf("create uploads dir: %w", err)
	}
	return uploadsDir, nil
}

func renderPDF(htmlContent, appURL, outputPath string) error {
	renderSem <- struct{}{}
	defer func() { <-renderSem }()

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoSandbox,
		chromedp.Flag("disable-setuid-sandbox", true),
	)
	if execPath := os.Getenv("EXECUTABLE_PATH"); execPath != "" {
		opts = append(opts, chromedp.ExecPath(execPath))
	}

	// Write rendered HTML to a temp file served by the same Fiber server.
	// chromedp.Navigate then loads it as a real URL so all linked resources
	// (styles.css, Google Fonts) are fetched and applied before PDF capture —
	// equivalent to Puppeteer's waitUntil:"networkidle0".
	tempName := fmt.Sprintf("_tmp_%d.html", time.Now().UnixNano())
	tempPath := filepath.Join(".", "public", tempName)
	if err := os.WriteFile(tempPath, []byte(htmlContent), 0644); err != nil {
		return fmt.Errorf("write temp html: %w", err)
	}
	defer os.Remove(tempPath)

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancelAlloc()

	ctx, cancelCtx := chromedp.NewContext(allocCtx)
	defer cancelCtx()

	var pdfBuf []byte
	err := chromedp.Run(ctx,
		// Navigate blocks until the page load event fires (CSS + fonts loaded)
		chromedp.Navigate(appURL+"/"+tempName),
		// equivalent to page.addStyleTag({ content: "@page:first {margin-top: 0;}" })
		chromedp.Evaluate(`
			const s = document.createElement('style');
			s.textContent = '@page:first { margin-top: 0; }';
			document.head.appendChild(s);
		`, nil),
		chromedp.ActionFunc(func(ctx context.Context) error {
			buf, _, err := page.PrintToPDF().
				WithPrintBackground(true).
				WithPaperWidth(8.27).   // A4
				WithPaperHeight(11.69). // A4
				WithMarginTop(0.8333).  // 80px @ 96dpi
				WithMarginBottom(0.8333).
				WithMarginLeft(0).
				WithMarginRight(0).
				WithDisplayHeaderFooter(true).
				WithHeaderTemplate(`<div></div>`).
				WithFooterTemplate(`<div style="width:100%;height:40px;font-size:12px;text-align:end;font-family:Arial;">` +
					`<span class="pageNumber"></span>/<span class="totalPages" style="margin-right:50px"></span>` +
					`</div>`).
				Do(ctx)
			if err != nil {
				return err
			}
			pdfBuf = buf
			return nil
		}),
	)
	if err != nil {
		return err
	}

	return os.WriteFile(outputPath, pdfBuf, 0644)
}
