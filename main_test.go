package main

import (
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// buildReal builds the real site, content.yaml and every theme, into a temp dir.
func buildReal(t *testing.T) (site, Content) {
	t.Helper()
	s := site{
		contentPath:  "content.yaml",
		themesDir:    "themes",
		staticDir:    "static",
		outDir:       filepath.Join(t.TempDir(), "public"),
		defaultTheme: "man",
	}
	if err := s.build(); err != nil {
		t.Fatal(err)
	}
	c, err := loadContent(s.contentPath)
	if err != nil {
		t.Fatal(err)
	}
	return s, c
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var (
	hiddenRE = []*regexp.Regexp{
		regexp.MustCompile(`(?is)<script\b.*?</script>`),
		regexp.MustCompile(`(?is)<style\b.*?</style>`),
		regexp.MustCompile(`(?is)<noscript\b.*?</noscript>`),
	}
	tagRE   = regexp.MustCompile(`<[^>]*>`)
	spaceRE = regexp.MustCompile(`\s+`)
)

// visibleText is roughly what a reader sees of an HTML page, whitespace collapsed.
func visibleText(page string) string {
	for _, re := range hiddenRE {
		page = re.ReplaceAllString(page, " ")
	}
	return collapse(html.UnescapeString(tagRE.ReplaceAllString(page, "")))
}

func collapse(s string) string { return strings.TrimSpace(spaceRE.ReplaceAllString(s, " ")) }

// The point of the whole design: every theme, and the plain-text version, says everything in
// content.yaml. Add a line there and this names each theme that doesn't show it yet.
func TestEveryThemeShowsAllContent(t *testing.T) {
	s, c := buildReal(t)
	themes, err := s.themes()
	if err != nil {
		t.Fatal(err)
	}
	urls := []string{}
	for _, l := range c.Links {
		urls = append(urls, l.URL)
	}
	for _, m := range linkRE.FindAllStringSubmatch(c.Work+" "+c.Intro, -1) {
		urls = append(urls, m[2])
	}

	for _, theme := range themes {
		t.Run(theme, func(t *testing.T) {
			page := read(t, filepath.Join(s.outDir, theme, "index.html"))
			text := visibleText(page)
			for _, want := range c.Texts() {
				if !strings.Contains(text, collapse(want)) {
					t.Errorf("doesn't show %q", want)
				}
			}
			for _, u := range urls {
				if !strings.Contains(page, `href="`+u+`"`) {
					t.Errorf("doesn't link to %s", u)
				}
			}
			if !strings.Contains(page, "data-shuffle") {
				t.Error("has no shuffle link (an element with data-shuffle)")
			}
		})
	}

	t.Run("plain text", func(t *testing.T) {
		txt := read(t, filepath.Join(s.outDir, "index.txt"))
		text := collapse(txt)
		for _, want := range c.Texts() {
			if !strings.Contains(text, collapse(want)) {
				t.Errorf("doesn't show %q", want)
			}
		}
		for _, u := range urls {
			if !strings.Contains(txt, u) {
				t.Errorf("doesn't show %s", u)
			}
		}
		for i, line := range strings.Split(txt, "\n") {
			if n := utf8.RuneCountInString(line); n > textWidth {
				t.Errorf("line %d is %d columns wide: %q", i+1, n, line)
			}
		}
	})
}

func TestIndexAndShuffle(t *testing.T) {
	s, _ := buildReal(t)
	themes, _ := s.themes()

	index := read(t, filepath.Join(s.outDir, "index.html"))
	if !strings.Contains(index, "location.replace") || !strings.Contains(index, "<noscript>") {
		t.Error("index.html should carry the random-theme script and the noscript links")
	}
	if !strings.Contains(index, `href="/man/style.css"`) {
		t.Error("index.html should be the default theme, man")
	}

	for i, theme := range themes {
		page := read(t, filepath.Join(s.outDir, theme, "index.html"))
		if strings.Contains(page, "location.replace") || strings.Contains(page, "<noscript>") {
			t.Errorf("%s: only the index should redirect", theme)
		}
		next := themes[(i+1)%len(themes)]
		if !strings.Contains(page, `href="/`+next+`/" data-shuffle`) {
			t.Errorf("%s: shuffle link should fall back to the next theme, %s", theme, next)
		}
		if _, err := os.Stat(filepath.Join(s.outDir, theme, "style.css")); err != nil {
			t.Errorf("%s: %v", theme, err)
		}
	}
	if _, err := os.Stat(filepath.Join(s.outDir, "404.html")); err != nil {
		t.Error(err)
	}
}

func TestLoadContentErrors(t *testing.T) {
	good := read(t, "content.yaml")
	for name, src := range map[string]string{
		"unknown key":   good + "\nnmae: typo\n",
		"missing name":  strings.Replace(good, "\nname: ", "\n# name: ", 1),
		"http link":     strings.Replace(good, "url: https://github.com", "url: http://github.com", 1),
		"not yaml":      "name: [unclosed\n",
		"empty content": "",
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "content.yaml")
			if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := loadContent(path); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestBuildRefusesToEmptySourceDirs(t *testing.T) {
	for _, out := range []string{".", "/", "themes", "static"} {
		s := site{contentPath: "content.yaml", themesDir: "themes", staticDir: "static", outDir: out, defaultTheme: "man"}
		if err := s.build(); err == nil {
			t.Errorf("build into %q should be refused", out)
		}
	}
}

func TestInline(t *testing.T) {
	got := string(inline(`<b> & [green.ai](https://green.ai) [x](javascript:alert(1))`))
	want := `&lt;b&gt; &amp; <a href="https://green.ai">green.ai</a> [x](javascript:alert(1))`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestYamlQuote(t *testing.T) {
	for in, want := range map[string]string{
		"Cloud Native":          "Cloud Native",
		"CI/CD":                 "CI/CD",
		"Hi there, I'm x!":      `&#34;Hi there, I&#39;m x!&#34;`,
		`a "quoted": thing`:     `&#34;a \&#34;quoted\&#34;: thing&#34;`,
		"see: [g](https://g.x)": `&#34;see: <a href="https://g.x">g</a>&#34;`,
	} {
		// Compare as the browser shows it.
		if got := html.UnescapeString(string(yamlQuote(in))); got != html.UnescapeString(want) {
			t.Errorf("yamlQuote(%q) = %q, want %q", in, got, html.UnescapeString(want))
		}
	}
}

func TestWrap(t *testing.T) {
	long := strings.Repeat("word ", 40)
	got := wrap("  * ", long)
	lines := strings.Split(got, "\n")
	if len(lines) < 3 {
		t.Fatalf("expected several lines, got %q", got)
	}
	for i, l := range lines {
		if len(l) > textWidth {
			t.Errorf("line %d too long: %q", i, l)
		}
		if i == 0 && !strings.HasPrefix(l, "  * word") || i > 0 && !strings.HasPrefix(l, "    word") {
			t.Errorf("line %d badly indented: %q", i, l)
		}
	}
	if got := wrap("", "see [this](https://x.y)"); got != "see this" {
		t.Errorf("links should be reduced to their text, got %q", got)
	}
}

func TestKebabAndHash(t *testing.T) {
	if got := kebab("Zander Hornung Havgaard"); got != "zander-hornung-havgaard" {
		t.Error(got)
	}
	if got := kebab("CI/CD"); got != "ci-cd" {
		t.Error(got)
	}
	if a, b := shortHash("x"), shortHash("x"); a != b || len(a) != 7 {
		t.Errorf("hash should be stable and 7 long: %q %q", a, b)
	}
}
