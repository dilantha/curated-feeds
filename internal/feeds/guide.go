package feeds

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// renderGuide keeps HTML and PDF content identical by printing the same HTML.
func renderGuide(markdown []byte) ([]byte, []byte, error) {
	dir, err := os.MkdirTemp("", "feed-guide-")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(dir)
	style := `<style>
:root { color-scheme: light; }
body { font: 17px/1.65 system-ui, sans-serif; color: #20303d; background: #fff; max-width: 760px; margin: 40px auto; padding: 0 24px; }
#title-block-header { display: none; }
th:first-child, td:first-child { min-width: 75px; }
h1,h2,h3 { line-height: 1.2; color: #143e49; }
h1 { font-size: 2.2em; } h2 { margin-top: 2em; border-bottom: 1px solid #cddadb; padding-bottom: .35em; }
a { color: #006875; text-decoration: underline; overflow-wrap: anywhere; }
table { border-collapse: collapse; width: 100%; font-size: .88em; }
th,td { border: 1px solid #cddadb; padding: .65em; text-align: left; vertical-align: top; }
th { background: #edf4f3; } code { overflow-wrap: anywhere; }
li { margin: .4em 0; }
@page { size: A4; margin: 18mm; @bottom-center { content: counter(page); font: 10pt sans-serif; color: #52646c; } }
@media print { body { font: 10pt/1.5 sans-serif; max-width: none; margin: 0; padding: 0; } h1 { font-size: 24pt; } h2 { font-size: 16pt; } h3 { font-size: 12pt; } h1,h2,h3 { break-after: avoid; } tr { break-inside: avoid; } p,li { orphans: 3; widows: 3; } }
@media screen and (max-width: 600px) { body { margin: 20px auto; padding: 0 16px; } table { font-size: .8em; } th,td { padding: .35em; } }
</style>`
	css := filepath.Join(dir, "style.html")
	if err = os.WriteFile(css, []byte(style), 0600); err != nil {
		return nil, nil, err
	}
	cmd := exec.Command("pandoc", "--from=gfm", "--to=html5", "--standalone", "--metadata=title:Start reading with RSS", "--metadata=lang:en-AU", "--include-in-header="+css)
	formatted := strings.ReplaceAll(string(markdown), "The instructions below use plain-text Markdown: headings start with # and\nlinks appear as [label](address). Copy an address into your browser to open it.\n\n", "")
	formatted = strings.ReplaceAll(formatted, "START HERE\n\nOpen this file in any text editor. No development tools are needed.\n\n", "")
	cmd.Stdin = strings.NewReader(formatted)
	html, err := cmd.Output()
	if err != nil {
		return nil, nil, fmt.Errorf("generate HTML guide (requires pandoc): %w", err)
	}
	htmlPath, pdfPath := filepath.Join(dir, "START-HERE.html"), filepath.Join(dir, "START-HERE.pdf")
	if err = os.WriteFile(htmlPath, html, 0600); err != nil {
		return nil, nil, err
	}
	// Print the same self-contained HTML, preserving external help links.
	cmd = exec.Command("weasyprint", htmlPath, pdfPath)
	if err = cmd.Run(); err != nil {
		return nil, nil, fmt.Errorf("generate PDF guide (requires WeasyPrint): %w", err)
	}
	pdf, err := os.ReadFile(pdfPath)
	return html, pdf, err
}
