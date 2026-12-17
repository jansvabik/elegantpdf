package elegantpdf

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
)

// The design and the fonts it uses, which scripts/fonts.py builds.
//
//go:embed assets/typst assets/fonts/ttf
var assets embed.FS

// MainFile is the file of a Project that Typst compiles.
const MainFile = "main.typ"

const (
	designFile = "elegantpdf.typ"
	metaFile   = "meta.json"
)

var accentPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

const defaultAccent = "#1f4fd8"

// Project is a document converted to Typst: MainFile, the design it imports,
// the front matter as data and the document's images. Compile it with the
// typst command and the Fonts on its font path, as Renderer does.
type Project struct {
	// Files maps a slash-separated path in the project to the file's content.
	Files map[string][]byte
}

// meta is the front matter as the design reads it from meta.json.
type meta struct {
	Title         string      `json:"title"`
	DocumentTitle string      `json:"documentTitle"`
	Subtitle      string      `json:"subtitle"`
	Lang          string      `json:"lang"`
	Accent        string      `json:"accent"`
	Footer        string      `json:"footer"`
	TOC           bool        `json:"toc"`
	Fields        [][2]string `json:"fields"`
	Labels        struct {
		Contents string `json:"contents"`
		Done     string `json:"done"`
		Open     string `json:"open"`
	} `json:"labels"`
}

// Typst converts markdown to a Typst project. It needs no Typst installation,
// so it also runs as WebAssembly.
func Typst(markdown []byte, opts Options) (*Project, error) {
	images := imageReader{files: opts.Assets, budget: opts.MaxBytes}
	if images.budget <= 0 {
		images.budget = DefaultMaxBytes
	}
	if err := images.spend(int64(len(markdown))); err != nil {
		return nil, err
	}
	fm, body, err := splitFrontMatter(markdown)
	if err != nil {
		return nil, err
	}
	lang := localeFor(firstOf(opts.Lang, fm.Lang, "en"))
	accent := firstOf(opts.Accent, fm.Accent, defaultAccent)
	if !accentPattern.MatchString(accent) {
		return nil, fmt.Errorf("%w: accent %q is not a #rrggbb colour", ErrInvalidDocument, accent)
	}

	doc := parseMarkdown(body, lang)
	if fm.Title == "" {
		fm.Title = takeTitle(doc, body)
	}
	w := newTypstWriter(doc, body, lang, &images, fm.Title != "")
	w.raw("#import " + typstString(designFile) + ": *\n")
	w.raw("#show: elegant.with(json(" + typstString(metaFile) + "))\n\n")
	if err := w.blocks(doc, true); err != nil {
		return nil, err
	}
	w.raw("\n")

	m := meta{
		Title:    lang.bind(fm.Title),
		Subtitle: lang.bind(fm.Subtitle),
		Lang:     lang.code,
		Accent:   accent,
		Footer:   firstOf(fm.Footer, fm.Title),
		TOC:      (opts.TOC || fm.TOC) && hasContents(doc),
		Fields:   make([][2]string, 0, len(fm.Meta)),
	}
	// Accessible PDFs must have a title.
	m.DocumentTitle = firstOf(fm.Title, firstHeading(doc, body), lang.untitled)
	m.Labels.Contents, m.Labels.Done, m.Labels.Open = lang.contents, lang.done, lang.open
	for _, f := range fm.Meta {
		m.Fields = append(m.Fields, [2]string{f.Label, lang.bind(f.Value)})
	}
	data, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}

	files := w.files
	files[MainFile] = []byte(w.b.String())
	files[metaFile] = data
	err = fs.WalkDir(assets, "assets/typst", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files[path.Base(p)], err = assets.ReadFile(p)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &Project{Files: files}, nil
}

// WriteDir writes the project's files into dir, which must exist.
func (p *Project) WriteDir(dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }() // nothing buffered: files are closed below
	for name, data := range p.Files {
		if d := path.Dir(name); d != "." {
			if err := root.MkdirAll(d, 0o755); err != nil {
				return err
			}
		}
		if err := root.WriteFile(name, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Fonts are the fonts the design uses, with their licences. Pass them to
// Typst's font path when compiling a Project yourself.
func Fonts() fs.FS {
	sub, err := fs.Sub(assets, "assets/fonts/ttf")
	if err != nil {
		panic(err) // the path is fixed at build time
	}
	return sub
}
