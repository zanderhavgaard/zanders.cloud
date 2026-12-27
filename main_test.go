package main

import (
	"html"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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
		if l.URL != "" {
			urls = append(urls, l.URL)
		}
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
			if strings.Contains(page, `href=""`) {
				t.Error("has an empty link; a link in content.yaml may lack a url")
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

var bannerName = regexp.MustCompile(`<span><b>([^<]+)</b> <i>`)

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

	if !strings.HasSuffix(index, curlHint) {
		t.Error("index.html should end by telling curl about index.txt")
	}
	gallery := read(t, filepath.Join(s.outDir, "themes", "index.html"))
	if !strings.Contains(gallery, `href="/index.txt"`) {
		t.Error("the gallery should link to the plain-text version")
	}
	if !strings.Contains(gallery, `href="https://github.com/zanderhavgaard/zanders.cloud"`) {
		t.Error("the gallery should link to the source: on phones the banner has no room for it")
	}
	for i, theme := range themes {
		page := read(t, filepath.Join(s.outDir, theme, "index.html"))
		if strings.Contains(page, "location.replace") || strings.Contains(page, "<noscript>") {
			t.Errorf("%s: only the index should redirect", theme)
		}
		if !strings.Contains(page, `<nav id="theme-banner"`) || !strings.Contains(page, `href="/">Show me another</a>`) || !strings.Contains(page, `href="/themes/"`) || !strings.Contains(page, `<a class="source" href="https://github.com/`) {
			t.Errorf("%s: should start with the theme banner, linking to the gallery and the front page", theme)
		}
		if m := bannerName.FindStringSubmatch(page); m == nil || !strings.Contains(gallery, `<a href="/`+theme+`/">`+m[1]+`</a>`) {
			t.Errorf("%s: the banner should call it what the gallery does", theme)
		}
		if !strings.Contains(gallery, `<iframe src="/`+theme+`/"`) || !strings.Contains(gallery, `<a href="/`+theme+`/">`) {
			t.Errorf("%s: should have a preview and a link in the gallery", theme)
		}
		next := themes[(i+1)%len(themes)]
		if !strings.Contains(page, `href="/`+next+`/" data-shuffle`) {
			t.Errorf("%s: shuffle link should fall back to the next theme, %s", theme, next)
		}
		if _, err := os.Stat(filepath.Join(s.outDir, theme, "style.css")); err != nil {
			t.Errorf("%s: %v", theme, err)
		}
	}
	for _, name := range []string{"404.html", "banner.css", "gallery.css", "gallery.js", "onedark.css"} {
		if _, err := os.Stat(filepath.Join(s.outDir, name)); err != nil {
			t.Error(err)
		}
	}
}

// The preview server should answer like the real one, 404 page included.
func TestServeFile(t *testing.T) {
	s, _ := buildReal(t)
	for path, want := range map[string]int{
		"/":           http.StatusOK,
		"/man/":       http.StatusOK,
		"/banner.css": http.StatusOK,
		"/nope":       http.StatusNotFound,
		"/man/nope/":  http.StatusNotFound,
		"/fonts/":     http.StatusNotFound, // a folder without a page in it
	} {
		w := httptest.NewRecorder()
		s.serveFile(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != want {
			t.Errorf("%s: got status %d, want %d", path, w.Code, want)
		}
		if is404 := strings.Contains(w.Body.String(), "no one can hear you 404"); is404 != (want == http.StatusNotFound) {
			t.Errorf("%s: has the 404 page: %v", path, is404)
		}
	}
}

func TestLoadCatalog(t *testing.T) {
	file := filepath.Join(t.TempDir(), "catalog.yaml")
	load := func(src string) ([]category, error) {
		if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return loadCatalog(file, []string{"man", "new-one"})
	}
	got, err := load("- category: Docs\n  services:\n    - { theme: man, name: Docs, about: Read them. }\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "Recently launched" || len(got[0].Services) != 1 || got[0].Services[0].Theme != "new-one" {
		t.Errorf("a theme that isn't listed should be under Recently launched, got %+v", got)
	}
	for name, src := range map[string]string{
		"no such theme": "- category: Docs\n  services:\n    - { theme: gone, name: Gone, about: Gone. }\n",
		"listed twice":  "- category: Docs\n  services:\n    - { theme: man, name: A, about: A. }\n    - { theme: man, name: B, about: B. }\n",
		"no about":      "- category: Docs\n  services:\n    - { theme: man, name: A }\n",
		"unknown key":   "- category: Docs\n  services:\n    - { theme: man, name: A, about: A., nmae: A }\n",
	} {
		if _, err := load(src); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestLoadContentErrors(t *testing.T) {
	good := read(t, "content.yaml")
	for name, src := range map[string]string{
		"unknown key":   good + "\nnmae: typo\n",
		"missing name":  strings.Replace(good, "\nname: ", "\n# name: ", 1),
		"http link":     strings.Replace(good, "url: https://github.com", "url: http://github.com", 1),
		"empty link":    strings.Replace(good, "\nlinks:\n", "\nlinks:\n  - name: nowhere\n", 1),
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

// Every url(/...), href="/..." and src="/..." in the built site leads to a file: a theme's
// fonts, scripts and stylesheets are easy to misspell, and fail silently.
func TestLocalReferencesExist(t *testing.T) {
	s, _ := buildReal(t)
	refRE := regexp.MustCompile(`(?:url\(|(?:href|src)=")(/[^")#]*)`)
	err := filepath.WalkDir(s.outDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || (filepath.Ext(path) != ".html" && filepath.Ext(path) != ".css") {
			return err
		}
		for _, m := range refRE.FindAllStringSubmatch(read(t, path), -1) {
			if _, err := os.Stat(filepath.Join(s.outDir, filepath.FromSlash(m[1]))); err != nil {
				t.Errorf("%s: %v", path, err)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestMix(t *testing.T) {
	got, err := mix("a", []string{"a0", "a1", "a2"}, "b", []string{"b0"})
	want := []mixed{{"a", "a0", 0}, {"b", "b0", 0}, {"a", "a1", 1}, {"a", "a2", 2}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
	for _, args := range [][]any{{"a"}, {"a", "not a list"}, {1, []string{"x"}}} {
		if _, err := mix(args...); err == nil {
			t.Errorf("mix(%v) should be an error", args)
		}
	}
}

func TestTrack(t *testing.T) {
	var got []string
	for i := range 5 {
		got = append(got, track(i, 5))
	}
	if want := []string{"A1", "A2", "A3", "B1", "B2"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestCenter(t *testing.T) {
	for in, want := range map[string]string{"ab": " ab  ", "blåbær": "blåbær", "øl": " øl  "} {
		if got := center(5, in); got != want {
			t.Errorf("center(5, %q) = %q, want %q", in, got, want)
		}
	}
}

func TestPixels(t *testing.T) {
	for r, g := range glyphs {
		rows := strings.Fields(g)
		if len(rows) != 5 {
			t.Errorf("%c has %d rows, want 5", r, len(rows))
		}
		for _, row := range rows {
			if len(row) != 5 || strings.Trim(row, "#.") != "" {
				t.Errorf("%c has a bad row %q", r, row)
			}
		}
	}
	got := string(pixels("il <"))
	if !strings.Contains(got, `viewBox="0 0 11 13.1"`) || !strings.Contains(got, `<rect class="r0" x="0" y="0.00" width="5" height="1"/>`) {
		t.Errorf("unexpected drawing: %s", got)
	}
}
