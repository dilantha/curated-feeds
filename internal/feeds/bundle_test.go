package feeds

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestBundle(t *testing.T) {
	for _, tool := range []string{"pandoc", "weasyprint"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("bundle integration test requires " + tool)
		}
	}
	root := fixture(t)
	put(t, root, "feeds/second.yaml", strings.ReplaceAll(strings.ReplaceAll(get(t, root, "feeds/tools.yaml"), "example.org", "example.net"), "title: Tools", "title: Second"))
	put(t, root, "GETTING-STARTED.md", "# Import guide\nSnapshot and duplicate advice.\n")
	put(t, root, "LICENSE", "List licence")
	put(t, root, "LICENSE-CODE", "Code licence")
	// Stale exports and unrelated files must never leak into the release.
	put(t, root, "opml/old.opml", "stale")
	put(t, root, "opml/tools.opml", "stale")
	put(t, root, "private.txt", "must not be packaged")
	output := filepath.Join(t.TempDir(), "bundle.zip")
	if err := Bundle(root, "v1.2.3", output); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.OpenReader(output)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	files := map[string]string{}
	for _, f := range zr.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		files[strings.TrimPrefix(f.Name, "curated-feeds-v1.2.3/")] = string(b)
	}
	if len(files) != 8 || files["LICENSE"] != "List licence" || files["LICENSE-CODE"] != "Code licence" {
		t.Fatalf("unexpected archive contents: %v", files)
	}
	for _, text := range []string{"v1.2.3", "opml/tools.opml: Tools (1 feeds)", "opml/second.opml: Second (1 feeds)", "# Import guide", "Do not import every file"} {
		if !strings.Contains(files["START-HERE.txt"], text) {
			t.Fatalf("guide missing %q", text)
		}
	}
	if !strings.Contains(files["START-HERE.html"], "<h1") || !strings.Contains(files["START-HERE.html"], "Import guide") || !strings.HasPrefix(files["START-HERE.pdf"], "%PDF-") {
		t.Fatal("missing rendered guides")
	}
	var topic, all OPML
	for name, target := range map[string]*OPML{"opml/tools.opml": &topic, "opml/all.opml": &all} {
		data := []byte(files[name])
		if err := xml.Unmarshal(data, target); err != nil {
			t.Fatal(err)
		}
		imported, err := Import(bytes.NewReader(data))
		want := 1
		if name == "opml/all.opml" {
			want = 2
		}
		if err != nil || Count(imported) != want {
			t.Fatalf("invalid export %s: %v", name, err)
		}
	}
	if !reflect.DeepEqual(topic.Body.Outlines, all.Body.Outlines[1:]) || topic.Body.Outlines[0].Children[0].Children[0].Feed != "https://example.org/feed?a=1&b=2" {
		t.Fatal("exports lost feed URLs or folder structure")
	}
	if get(t, root, "opml/tools.opml") != "stale" {
		t.Fatal("bundle modified checked-in exports")
	}
}

func TestBundleRejectsInvalidInputs(t *testing.T) {
	for _, version := range []string{"", "1.0.0", "v1/../../other", "v1.0.0\ninjected"} {
		if err := Bundle(fixture(t), version, filepath.Join(t.TempDir(), "bundle.zip")); err == nil {
			t.Fatalf("accepted version %q", version)
		}
	}
	root := fixture(t)
	output := filepath.Join(t.TempDir(), "bundle.zip")
	if err := Bundle(root, "v1.0.0", output); err == nil {
		t.Fatal("accepted missing guide or licences")
	}
	put(t, root, "feeds/tools.yaml", "invalid: source")
	if err := Bundle(root, "v1.0.0", output); err == nil {
		t.Fatal("accepted invalid sources")
	}
}
