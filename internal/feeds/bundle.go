package feeds

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Bundle generates exports from validated sources, never from checked-in OPML.
// Only explicitly selected public documents and exports enter the archive.
func Bundle(root, version, output string) error {
	if !regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`).MatchString(version) {
		return fmt.Errorf("bundle version must be vMAJOR.MINOR.PATCH")
	}
	c, topics, err := Load(root)
	if err != nil {
		return err
	}
	files := map[string][]byte{}
	var all []Outline
	var guide strings.Builder
	fmt.Fprintf(&guide, "# %s\n\nRelease %s\n\n", md(c.Title), version)
	fmt.Fprintf(&guide, "Release notes: https://github.com/%s/%s/releases/tag/%s\n\n", c.GitHub.Owner, c.GitHub.Repo, version)
	guide.WriteString("## Choose how to read this guide\n\nOpen START-HERE.html in a browser or START-HERE.pdf in a PDF reader.\nThe text version is also available as START-HERE.txt.\n\nSTART HERE\n\nOpen this file in any text editor. No development tools are needed.\n\nChoose ONE import:\n\n- opml/all.opml: the entire collection, including every topic below.\n")
	for _, topic := range topics {
		folder := Outline{Text: topic.Title, Title: topic.Title, Children: outlines(topic)}
		data, err := opml(c, topic.Title, []Outline{folder})
		if err != nil {
			return err
		}
		files["opml/"+topic.Slug+".opml"] = data
		all = append(all, folder)
		fmt.Fprintf(&guide, "- opml/%s.opml: %s (%d feeds).\n", topic.Slug, topic.Title, Count(topic))
	}
	data, err := opml(c, "Everything", all)
	if err != nil {
		return err
	}
	files["opml/all.opml"] = data
	guide.WriteString("\nStart with one topic. Everything plus individual topics creates overlapping\nsubscriptions. Do not import every file. In the guide below, use the files\nin this bundle's opml folder instead of downloading the online copies.\nThe online links show the current collection, which may differ from this release.\n\nThe instructions below use plain-text Markdown: headings start with # and\nlinks appear as [label](address). Copy an address into your browser to open it.\n\n")
	for _, name := range []string{"LICENSE", "LICENSE-CODE", "GETTING-STARTED.md"} {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			return err
		}
		if name == "GETTING-STARTED.md" {
			guide.Write(data)
		} else {
			files[name] = data
		}
	}
	files["START-HERE.txt"] = []byte(guide.String())
	html, pdf, err := renderGuide(files["START-HERE.txt"])
	if err != nil {
		return err
	}
	files["START-HERE.html"] = html
	files["START-HERE.pdf"] = pdf
	// Validate each generated export before producing a downloadable archive.
	for name, data := range files {
		if strings.HasSuffix(name, ".opml") {
			if _, err := Import(bytes.NewReader(data)); err != nil {
				return fmt.Errorf("invalid bundled OPML %s: %w", name, err)
			}
		}
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	// Use stable entry ordering and timestamps.
	for _, name := range slices.Sorted(maps.Keys(files)) {
		header := &zip.FileHeader{Name: "curated-feeds-" + version + "/" + name, Method: zip.Deflate}
		header.SetModTime(time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC))
		header.SetMode(0644)
		w, err := zw.CreateHeader(header)
		if err != nil {
			return err
		}
		if _, err := io.Copy(w, bytes.NewReader(files[name])); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return os.WriteFile(output, buf.Bytes(), 0644)
}
