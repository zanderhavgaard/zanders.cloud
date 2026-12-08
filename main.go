// Command zanders.cloud renders the site: every Markdown page under content/ goes through one
// HTML template, and the files in static/ are copied alongside.
//
//	go run .                       build into public/
//	go run . -serve localhost:1111 serve public/, rebuilding on every request
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/alecthomas/chroma/v3"
	chromahtml "github.com/alecthomas/chroma/v3/formatters/html"
	"github.com/alecthomas/chroma/v3/lexers"
	highlighting "github.com/yuin/goldmark-highlighting/v3"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
	"go.yaml.in/yaml/v3"
)

func main() {
	s := site{}
	flag.StringVar(&s.contentDir, "content", "content", "directory of Markdown pages")
	flag.StringVar(&s.staticDir, "static", "static", "directory of files copied as they are")
	flag.StringVar(&s.templatePath, "template", "templates/page.html", "HTML template every page is rendered into")
	flag.StringVar(&s.outDir, "out", "public", "output directory; emptied on every build")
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
	contentDir, staticDir, templatePath, outDir string
}

// frontMatter is the YAML block between the two `---` lines that opens every page.
type frontMatter struct {
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
}

// page is what the template sees.
type page struct {
	frontMatter
	Content template.HTML
}

func (s site) build() error {
	switch filepath.Clean(s.outDir) {
	case ".", "/", filepath.Clean(s.contentDir), filepath.Clean(s.staticDir):
		return fmt.Errorf("refusing to empty %q to build into it", s.outDir)
	}
	tmpl, err := template.ParseFiles(s.templatePath)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(s.outDir); err != nil {
		return err
	}
	if err := os.CopyFS(s.outDir, os.DirFS(s.staticDir)); err != nil {
		return fmt.Errorf("copying static files: %w", err)
	}

	md := newMarkdown()
	return filepath.WalkDir(s.contentDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".md" {
			return err
		}
		rel, err := filepath.Rel(s.contentDir, path)
		if err != nil {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		p, err := md.render(src)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		var out bytes.Buffer
		if err := tmpl.Execute(&out, p); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		dst := filepath.Join(s.outDir, outputPath(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		// O_EXCL: two sources mapping to one output (about.md and about/index.md, or a static
		// file) is a mistake, not something to settle by build order.
		f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		_, err = f.Write(out.Bytes())
		return errors.Join(err, f.Close())
	})
}

// outputPath maps content/x.md to x/index.html, so pages get clean URLs (/x/) from a plain file
// server. index.md stays index.html, and 404.md becomes the 404.html static-web-server serves
// for missing pages.
func outputPath(rel string) string {
	stem := strings.TrimSuffix(rel, ".md")
	switch filepath.Base(stem) {
	case "index", "404":
		return stem + ".html"
	}
	return filepath.Join(stem, "index.html")
}

// serve rebuilds the whole site before answering each request, so an edit shows on the next
// reload. The site is small enough that this is instant, and there's no watcher to go stale.
func (s site) serve(addr string) error {
	var mu sync.Mutex
	files := http.FileServer(http.Dir(s.outDir))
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
		files.ServeHTTP(w, r)
	}))
}

type markdown struct {
	parser   parser.Parser
	renderer html.Renderer
}

func newMarkdown() markdown {
	return markdown{
		parser: parser.New(
			parser.WithAutoHeadingID(),
			parser.WithAttribute(), // `## Heading {#id .class}`
			parser.WithExtensions(
				extension.NewGFMParser(),
				extension.NewTypographerParser(),
				highlighting.NewParser(),
			),
		),
		renderer: html.New(
			// The content is ours, so raw HTML in it is allowed through.
			html.WithUnsafe(),
			html.WithExtensions(
				extension.NewGFMHTMLRenderer(),
				// Classes rather than inline colours, so the palette lives in style.css.
				highlighting.NewHTMLRenderer(highlighting.WithFormatterOptions(chromahtml.WithClasses(true))),
			),
		),
	}
}

func (m markdown) render(src []byte) (page, error) {
	fm, body, err := splitFrontMatter(src)
	if err != nil {
		return page{}, err
	}
	var buf bytes.Buffer
	if err := m.renderer.Render(&buf, body, m.parser.Parse(body)); err != nil {
		return page{}, err
	}
	return page{frontMatter: fm, Content: template.HTML(buf.String())}, nil
}

// splitFrontMatter separates the YAML front matter from the Markdown body. Front matter is
// required, since every page needs a title, and unknown keys are an error so a typo can't
// silently drop a value.
func splitFrontMatter(src []byte) (frontMatter, []byte, error) {
	var fm frontMatter
	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
	rest, ok := bytes.CutPrefix(src, []byte("---\n"))
	if !ok {
		return fm, nil, errors.New("missing front matter: the file must start with a --- line")
	}
	head, body, ok := bytes.Cut(rest, []byte("\n---\n"))
	if !ok {
		return fm, nil, errors.New("front matter is not closed with a --- line")
	}
	dec := yaml.NewDecoder(bytes.NewReader(head))
	dec.KnownFields(true)
	if err := dec.Decode(&fm); err != nil && !errors.Is(err, io.EOF) {
		return fm, nil, fmt.Errorf("front matter: %w", err)
	}
	if fm.Title == "" {
		return fm, nil, errors.New("front matter: title is required")
	}
	return fm, body, nil
}

// The terminal lexer highlights a shell session with a starship-style prompt: a context line
// such as "~ @ nostromo", then commands after "❯", then their output. Chroma's own
// shell-session lexer only recognises $, #, % and > as prompts.
func init() {
	lexers.Register(chroma.MustNewLexer(
		&chroma.Config{Name: "Terminal", Aliases: []string{"terminal"}, EnsureNL: true},
		func() chroma.Rules {
			return chroma.Rules{"root": {
				{Pattern: `^(❯)(\s*)(.*\n?)`, Type: chroma.ByGroups(chroma.GenericPrompt, chroma.Text, chroma.Using("bash"))},
				{Pattern: `^(\S+)( @ )(\S+)(\n?)`, Type: chroma.ByGroups(chroma.NameVariable, chroma.Punctuation, chroma.NameLabel, chroma.Text)},
				{Pattern: `^.+\n?`, Type: chroma.GenericOutput},
				{Pattern: `\n`, Type: chroma.Text},
			}}
		},
	))
}
