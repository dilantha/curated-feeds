package feeds

import (
	"encoding/xml"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

func md(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return strings.NewReplacer("\\", "\\\\", "*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]", "`", "\\`", "#", "\\#", "|", "\\|", "\r", " ", "\n", " ").Replace(s)
}
func dest(s string) string {
	return strings.NewReplacer("(", "%28", ")", "%29", "<", "%3C", ">", "%3E").Replace(s)
}
func link(label, target string) string { return "[" + md(label) + "](" + dest(target) + ")" }
func outlines(t Topic) []Outline {
	var result []Outline
	for _, g := range t.Groups {
		o := Outline{Text: g.Name, Title: g.Name}
		for _, f := range g.Feeds {
			o.Children = append(o.Children, Outline{Text: f.Title, Title: f.Title, Type: "rss", Feed: f.Feed, Site: f.Site, Description: f.Description})
		}
		result = append(result, o)
	}
	return result
}
func opml(c Config, title string, items []Outline) ([]byte, error) {
	d := OPML{Version: "2.0"}
	d.Head.Title = c.Title + ": " + title
	d.Head.Owner = c.Curator.Name
	d.Body.Outlines = items
	b, e := xml.MarshalIndent(d, "", "  ")
	return append([]byte(xml.Header), append(b, '\n')...), e
}
func replaceSection(s, key, value string) (string, error) {
	start := "<!-- feeds:" + key + ":start -->"
	end := "<!-- feeds:" + key + ":end -->"
	if strings.Count(s, start) != 1 || strings.Count(s, end) != 1 {
		return "", fmt.Errorf("README requires one %s marker pair", key)
	}
	a := strings.Index(s, start) + len(start)
	b := strings.Index(s, end)
	if a > b {
		return "", fmt.Errorf("README markers out of order")
	}
	return s[:a] + "\n" + value + "\n" + s[b:], nil
}

// Build validates and renders everything before writing. Check mode only validates.
// The opml and topics directories are reserved for generated files.
func Build(root string, check bool) error {
	c, topics, e := Load(root)
	if e != nil {
		return e
	}
	files := map[string][]byte{}
	var all []Outline
	var index strings.Builder
	index.WriteString("# Topics\n\n")
	browse := "| Topic | Description | Feeds |\n| --- | --- | ---: |\n"
	downloads := "| Collection | Feeds |\n| --- | ---: |\n"
	total := 0
	raw := "https://raw.githubusercontent.com/" + url.PathEscape(c.GitHub.Owner) + "/" + url.PathEscape(c.GitHub.Repo) + "/" + strings.ReplaceAll(url.PathEscape(c.GitHub.Branch), "%2F", "/") + "/opml/"
	rows := ""
	for _, t := range topics {
		n := Count(t)
		total += n
		browse += fmt.Sprintf("| %s | %s | %d |\n", link(t.Title, "topics/"+t.Slug+".md"), md(t.Description), n)
		rows += fmt.Sprintf("| %s | %d |\n", link(t.Title, raw+t.Slug+".opml"), n)
		fmt.Fprintf(&index, "- %s — %d feeds\n", link(t.Title, t.Slug+".md"), n)
		var page strings.Builder
		fmt.Fprintf(&page, "# %s\n\n%s\n\n%d feeds · %s\n\n", md(t.Title), md(t.Description), n, link("Download OPML", "../opml/"+t.Slug+".opml"))
		for i, g := range t.Groups {
			fmt.Fprintf(&page, "- %s\n", link(g.Name, fmt.Sprintf("#group-%d", i+1)))
		}
		for i, g := range t.Groups {
			fmt.Fprintf(&page, "\n<a id=\"group-%d\"></a>\n\n## %s\n", i+1, md(g.Name))
			for _, f := range g.Feeds {
				fmt.Fprintf(&page, "\n### %s\n\n%s\n\n", link(f.Title, f.Site), md(f.Description))
				if f.Noisy {
					page.WriteString("High volume.\n\n")
				}
				fmt.Fprintln(&page, link("RSS feed", f.Feed))
			}
		}
		fmt.Fprintf(&page, "\n%s\n", link("Part of "+c.Title, "../README.md"))
		files["topics/"+t.Slug+".md"] = []byte(page.String())
		folder := Outline{Text: t.Title, Title: t.Title, Children: outlines(t)}
		b, err := opml(c, t.Title, []Outline{folder})
		if err != nil {
			return err
		}
		files["opml/"+t.Slug+".opml"] = b
		all = append(all, folder)
	}
	b, e := opml(c, "Everything", all)
	if e != nil {
		return e
	}
	files["opml/all.opml"] = b
	fmt.Fprintf(&index, "\n%s\n", link("Part of "+c.Title, "../README.md"))
	files["topics/README.md"] = []byte(index.String())
	readme, e := os.ReadFile(filepath.Join(root, "README.md"))
	if e != nil {
		return e
	}
	curator := md(c.Curator.Bio) + "\n\n"
	for i, l := range c.Curator.Links {
		if i > 0 {
			curator += " · "
		}
		curator += link(l.Label, l.URL)
	}
	sections := []struct{ key, value string }{{"intro", "# " + md(c.Title) + "\n\n" + md(c.Tagline)}, {"topics", strings.TrimSpace(browse)}, {"downloads", strings.TrimSpace(downloads + fmt.Sprintf("| %s | %d |\n", link("Everything", raw+"all.opml"), total) + rows)}, {"curator", strings.TrimSpace(curator)}}
	s := string(readme)
	for _, section := range sections {
		s, e = replaceSection(s, section.key, section.value)
		if e != nil {
			return e
		}
	}
	files["README.md"] = []byte(s)
	if check {
		return nil
	}
	for path, data := range files {
		p := filepath.Join(root, filepath.FromSlash(path))
		if e = os.MkdirAll(filepath.Dir(p), 0755); e != nil {
			return e
		}
		if e = os.WriteFile(p, data, 0644); e != nil {
			return e
		}
	}
	for _, pattern := range []string{"opml/*.opml", "topics/*.md"} {
		paths, e := filepath.Glob(filepath.Join(root, pattern))
		if e != nil {
			return e
		}
		for _, p := range paths {
			rel, e := filepath.Rel(root, p)
			if e != nil {
				return e
			}
			if _, ok := files[filepath.ToSlash(rel)]; !ok {
				if e = os.Remove(p); e != nil {
					return e
				}
			}
		}
	}
	return nil
}
