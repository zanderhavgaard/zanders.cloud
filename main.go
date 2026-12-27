// Command zanders.cloud renders the site: content.yaml holds everything the site says, and every
// theme under themes/ shows all of it in its own way.
//
//	go run .                       build into public/
//	go run . -serve localhost:1111 serve public/, rebuilding on every request
//
// Each theme is a folder with a page.html template and whatever files it needs (style.css);
// it is published at /<theme>/. The front page is the default theme with a small script that
// jumps to a random theme, so visitors with JavaScript get a different look each time and
// everyone else still gets a whole page. /themes/ is a gallery for picking one.
package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	texttemplate "text/template"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

func main() {
	s := site{}
	flag.StringVar(&s.contentPath, "content", "content.yaml", "everything the site says")
	flag.StringVar(&s.themesDir, "themes", "themes", "directory of themes, one folder each")
	flag.StringVar(&s.staticDir, "static", "static", "directory of files copied as they are")
	flag.StringVar(&s.outDir, "out", "public", "output directory; emptied on every build")
	flag.StringVar(&s.defaultTheme, "default", "man", "theme shown on / without JavaScript")
	serve := flag.String("serve", "", "serve the site on this address, rebuilding on every request")
	flag.Parse()

	if *serve != "" {
		log.Fatal(s.serve(*serve))
	}
	if err := s.build(); err != nil {
		log.Fatal(err)
	}
}

type site struct {
	contentPath, themesDir, staticDir, outDir, defaultTheme string
}

// Content is content.yaml. Text fields may hold Markdown-style links, [text](https://...).
type Content struct {
	Name        string   `yaml:"name"`
	Formerly    string   `yaml:"formerly"` // optional; themes may joke about it, none must show it
	Handle      string   `yaml:"handle"`
	Greeting    string   `yaml:"greeting"`
	Description string   `yaml:"description"` // the <meta> description, not shown on the page
	Location    string   `yaml:"location"`
	Host        string   `yaml:"host"`
	OS          string   `yaml:"os"`
	Editor      string   `yaml:"editor"`
	WM          string   `yaml:"wm"`
	Work        string   `yaml:"work"`
	Intro       string   `yaml:"intro"`
	Interests   []string `yaml:"interests"`
	Languages   []string `yaml:"languages"`
	About       []string `yaml:"about"`
	Facts       []string `yaml:"facts"`
	Hobbies     []string `yaml:"hobbies"`
	Links       []Link   `yaml:"links"`
}

type Link struct {
	Name  string `yaml:"name"`
	Label string `yaml:"label"`
	URL   string `yaml:"url"` // optional; without it the link is shown as plain text
	Note  string `yaml:"note"`
}

// Texts is every piece of text that each theme must show, as plain text (links reduced to
// their words). main_test.go checks every theme against it.
func (c Content) Texts() []string {
	t := []string{c.Name, c.Handle, c.Greeting, c.Location, c.Host, c.OS, c.Editor, c.WM, c.Work, c.Intro}
	t = append(t, c.Interests...)
	t = append(t, c.Languages...)
	t = append(t, c.About...)
	t = append(t, c.Facts...)
	t = append(t, c.Hobbies...)
	for _, l := range c.Links {
		t = append(t, l.Name, l.Label, l.Note)
	}
	for i := range t {
		t[i] = plain(t[i])
	}
	return slices.DeleteFunc(t, func(s string) bool { return s == "" })
}

func loadContent(path string) (Content, error) {
	var c Content
	src, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(src))
	dec.KnownFields(true) // a misspelt key is an error, not a silently missing line
	if err := dec.Decode(&c); err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	required := map[string]string{
		"name": c.Name, "handle": c.Handle, "greeting": c.Greeting, "description": c.Description,
		"location": c.Location, "host": c.Host, "os": c.OS, "editor": c.Editor, "wm": c.WM,
		"work": c.Work, "intro": c.Intro,
	}
	for _, key := range slices.Sorted(maps.Keys(required)) {
		if strings.TrimSpace(required[key]) == "" {
			return c, fmt.Errorf("%s: %s is required", path, key)
		}
	}
	for _, l := range c.Links {
		if l.Name == "" || l.URL == "" && l.Label == "" {
			return c, fmt.Errorf("%s: every link needs a name, and a label or a url", path)
		}
		if l.URL != "" && !strings.HasPrefix(l.URL, "https://") {
			return c, fmt.Errorf("%s: the url for %s must start with https://", path, l.Name)
		}
	}
	return c, nil
}

// page is what a theme's template sees.
type page struct {
	C       Content
	Theme   string   // this theme's name, which is also its folder and URL
	Themes  []string // every theme, sorted
	Next    string   // the theme after this one, for the shuffle link without JavaScript
	Service service  // what the gallery calls this theme
	IsIndex bool     // rendering / rather than /<theme>/
}

// sharedFile holds the partials every theme uses: the <head>, and the 404 page. plainFile is the
// text/template for /index.txt, the version for curl and other text-only clients.
// galleryFile is the page at /themes/ that shows them all.
const (
	sharedFile  = "_shared.html"
	plainFile   = "_plain.txt"
	galleryFile = "_gallery.html"
	catalogFile = "_gallery.yaml"
)

func (s site) build() error {
	switch filepath.Clean(s.outDir) {
	case ".", "/", filepath.Clean(s.themesDir), filepath.Clean(s.staticDir):
		return fmt.Errorf("refusing to empty %q to build into it", s.outDir)
	}
	c, err := loadContent(s.contentPath)
	if err != nil {
		return err
	}
	themes, err := s.themes()
	if err != nil {
		return err
	}
	if !slices.Contains(themes, s.defaultTheme) {
		return fmt.Errorf("default theme %q is not one of %v", s.defaultTheme, themes)
	}

	catalog, err := loadCatalog(filepath.Join(s.themesDir, catalogFile), themes)
	if err != nil {
		return err
	}
	services := map[string]service{}
	for _, c := range catalog {
		for _, v := range c.Services {
			services[v.Theme] = v
		}
	}

	if err := os.RemoveAll(s.outDir); err != nil {
		return err
	}
	if err := os.CopyFS(s.outDir, os.DirFS(s.staticDir)); err != nil {
		return fmt.Errorf("copying static files: %w", err)
	}

	shared := filepath.Join(s.themesDir, sharedFile)
	for i, theme := range themes {
		dir := filepath.Join(s.themesDir, theme)
		tmpl, err := template.New("page.html").Funcs(funcs).ParseFiles(shared, filepath.Join(dir, "page.html"))
		if err != nil {
			return err
		}
		p := page{C: c, Theme: theme, Themes: themes, Next: themes[(i+1)%len(themes)], Service: services[theme]}
		if err := render(tmpl, "page.html", p, filepath.Join(s.outDir, theme, "index.html")); err != nil {
			return fmt.Errorf("theme %s: %w", theme, err)
		}
		if err := copyAssets(dir, filepath.Join(s.outDir, theme)); err != nil {
			return fmt.Errorf("theme %s: %w", theme, err)
		}
		if theme == s.defaultTheme {
			p.IsIndex = true
			index := filepath.Join(s.outDir, "index.html")
			if err := render(tmpl, "page.html", p, index); err != nil {
				return fmt.Errorf("theme %s as index: %w", theme, err)
			}
			if err := appendTo(index, curlHint); err != nil {
				return fmt.Errorf("theme %s as index: %w", theme, err)
			}
			if err := render(tmpl, "404", p, filepath.Join(s.outDir, "404.html")); err != nil {
				return fmt.Errorf("404 page: %w", err)
			}
		}
	}

	gallery, err := template.New(galleryFile).Funcs(funcs).ParseFiles(filepath.Join(s.themesDir, galleryFile))
	if err != nil {
		return err
	}
	if err := render(gallery, galleryFile, galleryPage{page{C: c, Themes: themes}, catalog}, filepath.Join(s.outDir, "themes", "index.html")); err != nil {
		return fmt.Errorf("gallery: %w", err)
	}

	txt, err := texttemplate.New(plainFile).Funcs(textFuncs).ParseFiles(filepath.Join(s.themesDir, plainFile))
	if err != nil {
		return err
	}
	var out bytes.Buffer
	if err := txt.Execute(&out, page{C: c, Themes: themes}); err != nil {
		return fmt.Errorf("plain text: %w", err)
	}
	return writeNew(filepath.Join(s.outDir, "index.txt"), out.Bytes())
}

// themes lists the folders under themesDir that hold a page.html.
func (s site) themes() ([]string, error) {
	entries, err := os.ReadDir(s.themesDir)
	if err != nil {
		return nil, err
	}
	var themes []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(s.themesDir, e.Name(), "page.html")); err == nil {
			themes = append(themes, e.Name())
		}
	}
	if len(themes) == 0 {
		return nil, fmt.Errorf("no themes in %s", s.themesDir)
	}
	return themes, nil // ReadDir sorts by name
}

func render(tmpl *template.Template, name string, p any, dst string) error {
	var out bytes.Buffer
	if err := tmpl.ExecuteTemplate(&out, name, p); err != nil {
		return err
	}
	return writeNew(dst, out.Bytes())
}

// curlHint ends the front page, so it's the last thing left in the terminal of anyone who curls it.
// It can't be in a template: html/template drops comments.
const curlHint = `
<!--
  Hello, curl! That was a lot of HTML. The version for you is here:

    curl -L zanders.cloud/index.txt
-->
`

func appendTo(path, text string) error {
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(src, text...), 0o644)
}

// copyAssets copies a theme's files, all but its template, next to its rendered page.
func copyAssets(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path == filepath.Join(src, "page.html") {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return writeNew(filepath.Join(dst, rel), b)
	})
}

// writeNew refuses to overwrite: two things writing one output path (a theme named like a
// static folder, say) is a mistake, not something to settle by build order.
func writeNew(dst string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	return errors.Join(err, f.Close())
}

// The gallery's catalogue, _gallery.yaml: a service name and a category for each theme.

type galleryPage struct {
	page
	Catalog []category
}

type category struct {
	Name     string    `yaml:"category"`
	Services []service `yaml:"services"`
}

type service struct {
	Theme string `yaml:"theme"`
	Name  string `yaml:"name"`
	About string `yaml:"about"`
	Words string `yaml:"words"` // for the search, not shown
	Tag   string `yaml:"tag"`   // optional
}

// loadCatalog reads the catalogue and puts any theme it doesn't mention first, in a category of its
// own, so that a new theme is in the gallery from the start.
func loadCatalog(file string, themes []string) ([]category, error) {
	src, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var catalog []category
	dec := yaml.NewDecoder(bytes.NewReader(src))
	dec.KnownFields(true)
	if err := dec.Decode(&catalog); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	listed := map[string]bool{}
	for _, c := range catalog {
		for _, v := range c.Services {
			switch {
			case !slices.Contains(themes, v.Theme):
				return nil, fmt.Errorf("%s: there is no theme %q", file, v.Theme)
			case listed[v.Theme]:
				return nil, fmt.Errorf("%s: %s is listed twice", file, v.Theme)
			case v.Name == "" || v.About == "":
				return nil, fmt.Errorf("%s: %s needs a name and an about", file, v.Theme)
			}
			listed[v.Theme] = true
		}
	}
	launched := category{Name: "Recently launched"}
	for _, t := range themes {
		if !listed[t] {
			launched.Services = append(launched.Services, service{Theme: t, Name: t, About: "So new that marketing hasn't named it yet.", Tag: "New"})
		}
	}
	if len(launched.Services) > 0 {
		catalog = append([]category{launched}, catalog...)
	}
	return catalog, nil
}

// serve rebuilds the whole site before answering each request, so an edit shows on the next
// reload. The site is small enough that this is instant, and there's no watcher to go stale.
func (s site) serve(addr string) error {
	var mu sync.Mutex
	log.Printf("serving on http://%s", addr)
	return http.ListenAndServe(addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Held while serving too, so one request's rebuild can't delete files another is reading.
		mu.Lock()
		defer mu.Unlock()
		if err := s.build(); err != nil {
			log.Print(err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.serveFile(w, r)
	}))
}

// serveFile answers one request from the built site. What isn't there gets the site's own 404 page,
// as it does from static-web-server; http.FileServer would send a bare line of text.
func (s site) serveFile(w http.ResponseWriter, r *http.Request) {
	name := filepath.Join(s.outDir, filepath.FromSlash(path.Clean("/"+r.URL.Path)))
	info, err := os.Stat(name)
	if err == nil && info.IsDir() {
		_, err = os.Stat(filepath.Join(name, "index.html"))
	}
	if err == nil {
		http.FileServer(http.Dir(s.outDir)).ServeHTTP(w, r)
		return
	}
	page, err := os.ReadFile(filepath.Join(s.outDir, "404.html"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	if _, err := w.Write(page); err != nil {
		log.Print(err)
	}
}

// Template functions.

var funcs = template.FuncMap{
	"inline": inline,
	"plain":  plain,
	"yq":     yamlQuote,
	"kebab":  kebab,
	"hash":   shortHash,
	"upper":  strings.ToUpper,
	"lower":  strings.ToLower,
	"join":   strings.Join,
	"split":  strings.Fields,

	"contains": strings.Contains,
	"add":      add,
	"times":    times,
	"pick":     pick,
	"mix":      mix,
	"center":   center,
	"track":    track,
	"pixels":   pixels,
}

var linkRE = regexp.MustCompile(`\[([^\]]+)\]\((https://[^)\s]+)\)`)

// inline escapes text for HTML and turns its [text](https://...) links into <a> elements.
func inline(s string) template.HTML {
	return template.HTML(linkRE.ReplaceAllString(template.HTMLEscapeString(s), `<a href="$2">$1</a>`))
}

// plain reduces [text](url) links to their text.
func plain(s string) string {
	return linkRE.ReplaceAllString(s, "$1")
}

var yamlBareRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._/+()-]*$`)

// yamlQuote shows text as a YAML scalar, quoted only when it has to be, with any links kept.
func yamlQuote(s string) template.HTML {
	if yamlBareRE.MatchString(plain(s)) {
		return inline(s)
	}
	q := strconv.Quote(s)
	return template.HTML(`"`) + inline(q[1:len(q)-1]) + template.HTML(`"`)
}

var nonAlnumRE = regexp.MustCompile(`[^a-z0-9]+`)

// kebab turns "Cloud Native" into "cloud-native".
func kebab(s string) string {
	return strings.Trim(nonAlnumRE.ReplaceAllString(strings.ToLower(plain(s)), "-"), "-")
}

// shortHash gives text a stable, git-looking seven-character hash.
func shortHash(s string) string {
	sum := sha1.Sum([]byte(s))
	return hex.EncodeToString(sum[:])[:7]
}

func add(ns ...int) int {
	sum := 0
	for _, n := range ns {
		sum += n
	}
	return sum
}

func times(n int, step float64) float64 { return float64(n) * step }

// pick returns the i-th choice, starting over when they run out.
func pick(i int, choices ...string) string {
	return choices[i%len(choices)]
}

// mixed is one line of content out of mix: which list it came from, and where it was in it.
type mixed struct {
	Kind, Text string
	N          int
}

// mix takes turns between lists, so that a theme can shuffle different kinds of content
// together: mix "interest" .C.Interests "hobby" .C.Hobbies.
func mix(args ...any) ([]mixed, error) {
	if len(args)%2 != 0 {
		return nil, errors.New("mix: want pairs of a kind and a list")
	}
	var out []mixed
	for n, more := 0, true; more; n++ {
		more = false
		for i := 0; i < len(args); i += 2 {
			kind, ok := args[i].(string)
			list, ok2 := args[i+1].([]string)
			if !ok || !ok2 {
				return nil, fmt.Errorf("mix: got %T and %T, want a kind and a list", args[i], args[i+1])
			}
			if n < len(list) {
				out = append(out, mixed{kind, list[n], n})
				more = true
			}
		}
	}
	return out, nil
}

// center pads text with spaces on both sides to width characters.
func center(width int, s string) string {
	pad := max(0, width-utf8.RuneCountInString(s))
	return strings.Repeat(" ", pad/2) + s + strings.Repeat(" ", pad-pad/2)
}

// track numbers the i-th of n tracks on a record with two sides: A1, A2, B1.
func track(i, n int) string {
	if a := (n + 1) / 2; i >= a {
		return fmt.Sprintf("B%d", i-a+1)
	}
	return fmt.Sprintf("A%d", i+1)
}

// Functions for the plain-text template.

var textFuncs = texttemplate.FuncMap{
	"upper": strings.ToUpper,
	"join":  strings.Join,
	"urls":  urls,
	"wrap":  wrap,
	"underline": func(s, ch string) string {
		return strings.Repeat(ch, utf8.RuneCountInString(s))
	},
}

// textWidth is where wrap breaks lines: comfortably inside an 80-column terminal.
const textWidth = 78

// wrap reduces links in s to their text, then word-wraps it to textWidth. The first line starts
// with prefix ("  * "), and the rest are indented to line up under it.
func wrap(prefix, s string) string {
	indent := strings.Repeat(" ", utf8.RuneCountInString(prefix))
	var b strings.Builder
	line, n := prefix, utf8.RuneCountInString(prefix)
	empty := true
	for _, w := range strings.Fields(plain(s)) {
		wn := utf8.RuneCountInString(w)
		if !empty && n+1+wn > textWidth {
			b.WriteString(line + "\n")
			line, n, empty = indent, len(indent), true
		}
		if !empty {
			line, n = line+" ", n+1
		}
		line, n, empty = line+w, n+wn, false
	}
	b.WriteString(line)
	return b.String()
}

// urls lists the links in s as "text: url", for the plain-text version to print under it.
func urls(s string) []string {
	var out []string
	for _, m := range linkRE.FindAllStringSubmatch(s, -1) {
		out = append(out, m[1]+": "+m[2])
	}
	return out
}
