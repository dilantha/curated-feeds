package feeds

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

type Feed struct {
	Title       string `yaml:"title"`
	Feed        string `yaml:"feed"`
	Site        string `yaml:"site"`
	Description string `yaml:"description"`
	Noisy       bool   `yaml:"noisy,omitempty"`
	AllowStale  bool   `yaml:"allow_stale,omitempty"`
}
type Group struct {
	Name  string `yaml:"name"`
	Feeds []Feed `yaml:"feeds"`
}
type Topic struct {
	Title       string  `yaml:"title"`
	Description string  `yaml:"description"`
	Groups      []Group `yaml:"groups"`
	Slug        string  `yaml:"-"`
}
type Link struct {
	Label string `yaml:"label"`
	URL   string `yaml:"url"`
}
type Config struct {
	Title   string `yaml:"title"`
	Tagline string `yaml:"tagline"`
	Curator struct {
		Name  string `yaml:"name"`
		Bio   string `yaml:"bio"`
		Links []Link `yaml:"links"`
	} `yaml:"curator"`
	GitHub struct {
		Owner  string `yaml:"owner"`
		Repo   string `yaml:"repo"`
		Branch string `yaml:"branch"`
	} `yaml:"github"`
}
type Outline struct {
	Text        string    `xml:"text,attr"`
	Title       string    `xml:"title,attr"`
	Type        string    `xml:"type,attr,omitempty"`
	Feed        string    `xml:"xmlUrl,attr,omitempty"`
	Site        string    `xml:"htmlUrl,attr,omitempty"`
	Description string    `xml:"description,attr,omitempty"`
	Noisy       bool      `xml:"noisy,attr,omitempty"`
	Children    []Outline `xml:"outline"`
}
type OPML struct {
	XMLName xml.Name `xml:"opml"`
	Version string   `xml:"version,attr"`
	Head    struct {
		Title string `xml:"title"`
		Owner string `xml:"ownerName,omitempty"`
	} `xml:"head"`
	Body struct {
		Outlines []Outline `xml:"outline"`
	} `xml:"body"`
}

func Import(r io.Reader) (Topic, error) {
	var doc OPML
	if err := xml.NewDecoder(r).Decode(&doc); err != nil {
		return Topic{}, err
	}
	t := Topic{Title: doc.Head.Title, Description: "Imported feeds; edit this topic description before publishing."}
	var walk func([]Outline, []string)
	walk = func(items []Outline, path []string) {
		for _, o := range items {
			name := o.Title
			if name == "" {
				name = o.Text
			}
			if o.Feed != "" {
				group := strings.Join(path, " / ")
				if group == "" {
					group = "Ungrouped"
				}
				idx := -1
				for i, g := range t.Groups {
					if g.Name == group {
						idx = i
						break
					}
				}
				if idx < 0 {
					t.Groups = append(t.Groups, Group{Name: group})
					idx = len(t.Groups) - 1
				}
				t.Groups[idx].Feeds = append(t.Groups[idx].Feeds, Feed{Title: name, Feed: o.Feed, Site: o.Site, Description: o.Description, Noisy: o.Noisy})
			}
			if len(o.Children) > 0 {
				walk(o.Children, append(append([]string{}, path...), name))
			}
		}
	}
	walk(doc.Body.Outlines, nil)
	if len(t.Groups) == 0 {
		return t, fmt.Errorf("OPML contains no feeds")
	}
	return t, nil
}
func decode(path string, v any) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	d := yaml.NewDecoder(f)
	d.KnownFields(true)
	if e = d.Decode(v); e != nil {
		return fmt.Errorf("%s: %w", path, e)
	}
	var extra any
	if e = d.Decode(&extra); e != io.EOF {
		return fmt.Errorf("%s: expected one YAML document", path)
	}
	return nil
}
func validURL(s string) bool {
	u, e := url.Parse(s)
	return e == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(s, "\r\n\t ")
}
func required(values ...string) bool {
	for _, s := range values {
		if strings.TrimSpace(s) == "" {
			return false
		}
	}
	return true
}
func Load(root string) (Config, []Topic, error) {
	var c Config
	if e := decode(filepath.Join(root, "config.yaml"), &c); e != nil {
		return c, nil, e
	}
	if !required(c.Title, c.Tagline, c.Curator.Name, c.Curator.Bio, c.GitHub.Owner, c.GitHub.Repo, c.GitHub.Branch) {
		return c, nil, fmt.Errorf("config: missing required field")
	}
	for _, s := range []string{c.GitHub.Owner, c.GitHub.Repo, c.GitHub.Branch} {
		if strings.ContainsAny(s, "\r\n\t ?#\\") || strings.HasPrefix(s, "/") {
			return c, nil, fmt.Errorf("invalid GitHub path")
		}
	}
	for _, l := range c.Curator.Links {
		if !required(l.Label) || !validURL(l.URL) {
			return c, nil, fmt.Errorf("invalid curator link")
		}
	}
	paths, e := filepath.Glob(filepath.Join(root, "feeds", "*.yaml"))
	if e != nil {
		return c, nil, e
	}
	if len(paths) == 0 {
		return c, nil, fmt.Errorf("no topics found")
	}
	seen := map[string]string{}
	var topics []Topic
	for _, p := range paths {
		var t Topic
		if e := decode(p, &t); e != nil {
			return c, nil, e
		}
		t.Slug = strings.TrimSuffix(filepath.Base(p), ".yaml")
		if t.Slug == "" || t.Slug == "all" || t.Slug == "readme" {
			return c, nil, fmt.Errorf("reserved topic slug %q", t.Slug)
		}
		for _, r := range t.Slug {
			if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
				return c, nil, fmt.Errorf("invalid topic slug %q", t.Slug)
			}
		}
		if !required(t.Title, t.Description) || len(t.Groups) == 0 {
			return c, nil, fmt.Errorf("%s: missing topic fields", p)
		}
		groups := map[string]bool{}
		for _, g := range t.Groups {
			if !required(g.Name) || len(g.Feeds) == 0 || groups[g.Name] {
				return c, nil, fmt.Errorf("%s: empty or duplicate group", p)
			}
			groups[g.Name] = true
			for _, f := range g.Feeds {
				if !required(f.Title, f.Description) || !validURL(f.Feed) || !validURL(f.Site) {
					return c, nil, fmt.Errorf("%s: invalid fields for %q", p, f.Title)
				}
				u, _ := url.Parse(f.Feed)
				u.Scheme = strings.ToLower(u.Scheme)
				u.Host = strings.ToLower(u.Host)
				u.Fragment = ""
				key := u.String()
				if prev, ok := seen[key]; ok {
					return c, nil, fmt.Errorf("duplicate feed %s in %s and %s", f.Feed, prev, p)
				}
				seen[key] = p
			}
		}
		topics = append(topics, t)
	}
	return c, topics, nil
}
func Count(t Topic) int {
	n := 0
	for _, g := range t.Groups {
		n += len(g.Feeds)
	}
	return n
}
