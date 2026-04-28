package pdf

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/ledongthuc/pdf"
)

// ExtractText returns the plain text of a PDF. Tries pdftotext (poppler) first
// because it handles LinkedIn / multi-column / non-standard PDFs robustly,
// then falls back to ledongthuc/pdf for environments without poppler.
func ExtractText(data []byte) (string, error) {
	if t, err := extractWithPdftotext(data); err == nil && strings.TrimSpace(t) != "" {
		return t, nil
	} else if err != nil {
		log.Printf("pdf: pdftotext failed, falling back to ledongthuc/pdf: %v", err)
	}
	return extractWithLedongthuc(data)
}

// extractWithPdftotext shells out to poppler's pdftotext.
// `-layout` preserves visual order which works much better for LinkedIn exports.
func extractWithPdftotext(data []byte) (string, error) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		return "", fmt.Errorf("pdftotext not installed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pdftotext", "-layout", "-enc", "UTF-8", "-", "-")
	cmd.Stdin = bytes.NewReader(data)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("pdftotext: %w (%s)", err, stderr.String())
	}
	return stdout.String(), nil
}

// extractWithLedongthuc uses the pure-Go parser with panic recovery.
// LinkedIn / Adobe-exported PDFs sometimes trigger panics ("def of non-name" etc.).
func extractWithLedongthuc(data []byte) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("pdf parser panicked: %v", r)
			out = ""
		}
	}()
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("read pdf: %w", err)
	}
	var b strings.Builder
	for i := 1; i <= r.NumPage(); i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}
		txt, perr := p.GetPlainText(nil)
		if perr != nil {
			continue
		}
		b.WriteString(txt)
		b.WriteString("\n")
	}
	if b.Len() > 0 {
		return b.String(), nil
	}
	return fallbackTextStream(data)
}

// fallbackTextStream is used when GetPlainText returns nothing.
func fallbackTextStream(data []byte) (string, error) {
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}
	rd, err := r.GetPlainText()
	if err != nil {
		return "", err
	}
	b, err := io.ReadAll(rd)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// keep import used in case the package was empty.
var _ = os.Stdout
