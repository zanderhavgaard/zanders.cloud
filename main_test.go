package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeSite lays out a site in a temp dir; files maps paths relative to it to their contents.
func writeSite(t *testing.T, files map[string]string) site {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return site{
		contentDir:   filepath.Join(dir, "content"),
		staticDir:    filepath.Join(dir, "static"),
		templatePath: filepath.Join(dir, "page.html"),
		outDir:       filepath.Join(dir, "public"),
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

const tmpl = `<title>{{.Title}}</title><meta content="{{.Description}}">{{.Content}}`

func TestBuild(t *testing.T) {
	s := writeSite(t, map[string]string{
		"page.html":         tmpl,
		"static/style.css":  "body{}",
		"content/index.md":  "---\ntitle: Home & away\ndescription: A test\n---\n\n## Hello {.big}\n\n```terminal\n~ @ host\n❯ ls\nfile\n```\n",
		"content/about.md":  "---\ntitle: About\n---\nabout\n",
		"content/404.md":    "---\ntitle: Missing\n---\ngone\n",
		"content/x/deep.md": "---\ntitle: Deep\n---\ndeep\n",
	})
	if err := s.build(); err != nil {
		t.Fatal(err)
	}

	index := read(t, filepath.Join(s.outDir, "index.html"))
	for _, want := range []string{
		"<title>Home &amp; away</title>",        // front matter, escaped by html/template
		`<meta content="A test">`,               //
		`<h2 class="big" id="hello">Hello</h2>`, // auto IDs and attributes
		`<span class="gp">❯</span>`,             // the terminal lexer's prompt
		`<span class="nl">host</span>`,          // and its context line
		`<span class="go">file`,                 // and output
	} {
		if !strings.Contains(index, want) {
			t.Errorf("index.html lacks %q:\n%s", want, index)
		}
	}
	for _, path := range []string{"about/index.html", "404.html", "x/deep/index.html", "style.css"} {
		if _, err := os.Stat(filepath.Join(s.outDir, path)); err != nil {
			t.Errorf("expected %s: %v", path, err)
		}
	}
}

func TestBuildEmptiesOutput(t *testing.T) {
	s := writeSite(t, map[string]string{
		"page.html":         tmpl,
		"static/.keep":      "",
		"content/index.md":  "---\ntitle: Home\n---\n",
		"public/stale.html": "left over from a page that was deleted",
	})
	if err := s.build(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.outDir, "stale.html")); !os.IsNotExist(err) {
		t.Errorf("stale.html survived the build: %v", err)
	}
}

func TestBuildRejectsCollisions(t *testing.T) {
	s := writeSite(t, map[string]string{
		"page.html":               tmpl,
		"static/about/index.html": "static",
		"content/about.md":        "---\ntitle: About\n---\n",
	})
	if err := s.build(); err == nil {
		t.Error("a page and a static file both writing about/index.html should fail the build")
	}
}

func TestFrontMatterErrors(t *testing.T) {
	for name, src := range map[string]string{
		"missing":     "# Just markdown\n",
		"unclosed":    "---\ntitle: x\n# body\n",
		"no title":    "---\ndescription: x\n---\n",
		"unknown key": "---\ntitle: x\ntitel: typo\n---\n",
		"bad yaml":    "---\ntitle: [x\n---\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := splitFrontMatter([]byte(src)); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestFrontMatterCRLF(t *testing.T) {
	fm, body, err := splitFrontMatter([]byte("---\r\ntitle: x\r\n---\r\nbody\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if fm.Title != "x" || string(body) != "body\n" {
		t.Errorf("got %+v, %q", fm, body)
	}
}
