package feeds

import (
	"context"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func put(t *testing.T, root, path, s string) {
	t.Helper()
	p := filepath.Join(root, path)
	if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(p, []byte(s), 0644); e != nil {
		t.Fatal(e)
	}
}
func get(t *testing.T, root, path string) string {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(root, path))
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	put(t, root, "config.yaml", `title: Other Collection
tagline: Other tagline
curator:
  name: Another Person
  bio: Another biography.
  links:
    - label: Example
      url: https://example.org/
github:
  owner: someone
  repo: reading
  branch: custom
`)
	put(t, root, "feeds/tools.yaml", `title: Tools
description: Developer tools.
groups:
  - name: Developer Tools & Services
    feeds:
      - title: 'Tools [news]'
        feed: https://example.org/feed?a=1&b=2
        site: https://example.org/
        description: 'Tools <script> & *news*.'
        noisy: true
`)
	var markers string
	for _, k := range []string{"intro", "topics", "downloads", "curator"} {
		markers += "<!-- feeds:" + k + ":start -->\n<!-- feeds:" + k + ":end -->\n"
	}
	put(t, root, "README.md", markers)
	return root
}
func TestImport(t *testing.T) {
	input := `<opml version="2.0"><head><title>Export</title></head><body><outline text="Top"><outline text="Nested"><outline text="A &amp; B" xmlUrl="https://example.org/feed" htmlUrl="https://example.org" noisy="true"/></outline></outline><outline text="Flat" xmlUrl="https://example.net/feed"/></body></opml>`
	topic, e := Import(strings.NewReader(input))
	if e != nil {
		t.Fatal(e)
	}
	if Count(topic) != 2 || topic.Groups[0].Name != "Top / Nested" || topic.Groups[1].Name != "Ungrouped" || topic.Groups[0].Feeds[0].Description != "" || !topic.Groups[0].Feeds[0].Noisy {
		t.Fatalf("unexpected import: %+v", topic)
	}
	if _, e := Import(strings.NewReader("<html/>")); e == nil {
		t.Fatal("accepted non-OPML")
	}
}
func TestBuild(t *testing.T) {
	root := fixture(t)
	if e := Build(root, false); e != nil {
		t.Fatal(e)
	}
	first := get(t, root, "opml/tools.opml")
	page := get(t, root, "topics/tools.md")
	readme := get(t, root, "README.md")
	var doc OPML
	if e := xml.Unmarshal([]byte(first), &doc); e != nil {
		t.Fatal(e)
	}
	if doc.Head.Title != "Other Collection: Tools" || doc.Head.Owner != "Another Person" || len(doc.Body.Outlines) != 1 || doc.Body.Outlines[0].Text != "Tools" || doc.Body.Outlines[0].Title != "Tools" || doc.Body.Outlines[0].Children[0].Text != "Developer Tools & Services" {
		t.Fatal("branding or XML round trip failed")
	}
	if !strings.Contains(page, "&lt;script&gt; &amp; \\*news\\*") || !strings.Contains(page, "Tools \\[news\\]") || !strings.Contains(page, "High volume") {
		t.Fatal(page)
	}
	if !strings.Contains(readme, "https://raw.githubusercontent.com/someone/reading/custom/opml/all.opml") || strings.Contains(readme, "Dilantha") {
		t.Fatal(readme)
	}
	if e := Build(root, false); e != nil {
		t.Fatal(e)
	}
	if first != get(t, root, "opml/tools.opml") || page != get(t, root, "topics/tools.md") || readme != get(t, root, "README.md") {
		t.Fatal("non-deterministic build")
	}
	var all OPML
	if e := xml.Unmarshal([]byte(get(t, root, "opml/all.opml")), &all); e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(doc.Body.Outlines, all.Body.Outlines) {
		t.Fatal("individual and combined OPML folder hierarchies differ")
	}
	if len(all.Body.Outlines[0].Children[0].Children) != 1 {
		t.Fatal("missing nested group")
	}
}
func TestRemoveTopicAndCheck(t *testing.T) {
	root := fixture(t)
	put(t, root, "feeds/old.yaml", strings.ReplaceAll(get(t, root, "feeds/tools.yaml"), "example.org", "old.example.org"))
	if e := Build(root, false); e != nil {
		t.Fatal(e)
	}
	if e := os.Remove(filepath.Join(root, "feeds/old.yaml")); e != nil {
		t.Fatal(e)
	}
	before := get(t, root, "README.md")
	if e := Build(root, true); e != nil {
		t.Fatal(e)
	}
	if before != get(t, root, "README.md") {
		t.Fatal("check wrote README")
	}
	if _, e := os.Stat(filepath.Join(root, "opml/old.opml")); e != nil {
		t.Fatal("check removed output")
	}
	if e := Build(root, false); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{"opml/old.opml", "topics/old.md"} {
		if _, e := os.Stat(filepath.Join(root, p)); !os.IsNotExist(e) {
			t.Fatalf("obsolete output remains: %s", p)
		}
	}
}
func TestValidation(t *testing.T) {
	for _, tc := range []struct{ name, old, new string }{{"missing description", "description: 'Tools <script> & *news*.'", "description: ''"}, {"invalid URL", "https://example.org/", "javascript:alert(1)"}, {"unknown field", "noisy: true", "noise: true"}} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture(t)
			put(t, root, "feeds/tools.yaml", strings.ReplaceAll(get(t, root, "feeds/tools.yaml"), tc.old, tc.new))
			if e := Build(root, true); e == nil {
				t.Fatal("expected validation failure")
			}
		})
	}
	t.Run("duplicate", func(t *testing.T) {
		root := fixture(t)
		put(t, root, "feeds/duplicate.yaml", get(t, root, "feeds/tools.yaml"))
		if e := Build(root, true); e == nil || !strings.Contains(e.Error(), "duplicate feed") {
			t.Fatal(e)
		}
	})
}
func TestHealth(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != UserAgent {
			t.Error("missing user agent")
		}
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/fresh", http.StatusMovedPermanently)
			return
		case "/blocked":
			w.WriteHeader(429)
			return
		case "/missing":
			w.WriteHeader(404)
			return
		case "/html":
			w.Write([]byte("<html>not a feed</html>"))
			return
		case "/json":
			w.Header().Set("Content-Type", "application/feed+json")
			w.Write([]byte(`{"version":"https://jsonfeed.org/version/1.1","title":"Test","items":[{"id":"1","content_text":"Hi","date_published":"2026-12-25T00:00:00Z"}]}`))
			return
		}
		date := "Fri, 25 Dec 2026 00:00:00 GMT"
		if r.URL.Path == "/old" {
			date = "Mon, 01 Jan 2024 00:00:00 GMT"
		}
		if r.URL.Path == "/undated" {
			date = ""
		}
		w.Write([]byte(`<?xml version="1.0"?><rss version="2.0"><channel><title>Test</title><link>https://example.org</link><description>Test</description><item><title>Post</title><pubDate>` + date + `</pubDate></item></channel></rss>`))
	}))
	defer server.Close()
	for _, tc := range []struct {
		path, status string
		allow        bool
	}{{"/fresh", "ok", false}, {"/redirect", "redirected", false}, {"/blocked", "blocked", false}, {"/missing", "failed", false}, {"/html", "failed", false}, {"/old", "stale", false}, {"/old", "ok", true}, {"/json", "ok", false}, {"/undated", "ok", false}} {
		t.Run(tc.path, func(t *testing.T) {
			h := CheckFeed(context.Background(), server.Client(), Feed{Feed: server.URL + tc.path, AllowStale: tc.allow}, now)
			if h.Status != tc.status {
				t.Fatalf("%+v", h)
			}
			if tc.path == "/undated" && h.Detail == "" {
				t.Fatal("unknown freshness not reported")
			}
		})
	}
}

func TestReservedSlug(t *testing.T) {
	for _, slug := range []string{"all", "readme"} {
		t.Run(slug, func(t *testing.T) {
			root := fixture(t)
			if e := os.Rename(filepath.Join(root, "feeds/tools.yaml"), filepath.Join(root, "feeds", slug+".yaml")); e != nil {
				t.Fatal(e)
			}
			if e := Build(root, true); e == nil {
				t.Fatal("accepted reserved output name")
			}
		})
	}
}

func TestHealthRetriesAndCancellation(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte(`<rss version="2.0"><channel><title>Test</title><link>https://example.org</link><description>Test</description></channel></rss>`))
	}))
	defer server.Close()
	h := CheckFeed(context.Background(), server.Client(), Feed{Feed: server.URL}, time.Now())
	if h.Status != "ok" || attempts != 3 {
		t.Fatalf("attempts=%d, result=%+v", attempts, h)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	h = CheckFeed(ctx, server.Client(), Feed{Feed: server.URL}, time.Now())
	if h.Status != "failed" || !strings.Contains(h.Detail, "canceled") {
		t.Fatalf("%+v", h)
	}
}
