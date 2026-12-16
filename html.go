package elegantpdf

import (
	"bytes"
	"embed"
	"encoding/base64"
	"errors"
	"fmt"
	"html/template"
	"regexp"
	"strings"

	"github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

//go:embed assets
var assets embed.FS

var pageTemplate = template.Must(template.ParseFS(assets, "assets/page.html"))

var accentPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

const defaultAccent = "#1f4fd8"

// heading is one line of the table of contents.
type heading struct {
	ID, Text string
	Level    int
}

// HTML returns the self-contained page that Render prints. It needs no browser.
func HTML(markdown []byte, opts Options) ([]byte, error) {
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

	md := newMarkdown(lang)
	doc := md.Parser().Parse(text.NewReader(body))
	if fm.Title == "" {
		fm.Title = takeTitle(doc, body)
	}
	headings := collectHeadings(doc, body)
	if err := prepare(doc, body, lang, &images); err != nil {
		return nil, err
	}
	var content bytes.Buffer
	if err := md.Renderer().Render(&content, body, doc); err != nil {
		return nil, fmt.Errorf("render markdown: %w", err)
	}

	css, err := stylesheet()
	if err != nil {
		return nil, err
	}
	for i := range fm.Meta {
		fm.Meta[i].Value = lang.bind(fm.Meta[i].Value)
	}
	for i := range headings {
		headings[i].Text = lang.bind(headings[i].Text)
	}
	var out bytes.Buffer
	err = pageTemplate.Execute(&out, map[string]any{
		"Lang":     lang.code,
		"Title":    lang.bind(fm.Title),
		"Subtitle": lang.bind(fm.Subtitle),
		"Meta":     fm.Meta,
		"Footer":   template.CSS(cssString(firstOf(fm.Footer, fm.Title))), //nolint:gosec // cssString escapes it
		"Accent":   template.CSS(accent),                                  //nolint:gosec // matched against accentPattern
		"Style":    template.CSS(css),                                     //nolint:gosec // our own embedded file
		"TOC":      (opts.TOC || fm.TOC) && len(headings) > 0,
		"TOCTitle": lang.contents,
		"Headings": headings,
		"Content":  template.HTML(lang.bindHTML(content.Bytes())), //nolint:gosec // goldmark drops raw HTML and unsafe links
	})
	return out.Bytes(), err
}

func newMarkdown(lang locale) goldmark.Markdown {
	return goldmark.New(
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(imageRenderer{}, 1))),
		goldmark.WithExtensions(
			extension.GFM,
			extension.Footnote,
			extension.DefinitionList,
			extension.NewTypographer(extension.WithTypographicSubstitutions(lang.quotes)),
			highlighting.NewHighlighting(highlighting.WithFormatOptions(html.WithClasses(true))),
		),
	)
}

// imageRenderer writes images that prepare has already inlined. goldmark's own
// renderer refuses SVG data URLs; in an <img> they cannot run scripts.
type imageRenderer struct{}

func (imageRenderer) RegisterFuncs(r renderer.NodeRendererFuncRegisterer) {
	r.Register(ast.KindImage, func(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		_, err := fmt.Fprintf(w, `<img src="%s" alt="%s">`,
			n.(*ast.Image).Destination, template.HTMLEscapeString(plainText(n, src)))
		return ast.WalkSkipChildren, err
	})
}

// takeTitle uses a leading level 1 heading as the document's title.
func takeTitle(doc ast.Node, src []byte) string {
	h, ok := doc.FirstChild().(*ast.Heading)
	if !ok || h.Level != 1 {
		return ""
	}
	title := plainText(h, src)
	doc.RemoveChild(doc, h)
	return title
}

func collectHeadings(doc ast.Node, src []byte) []heading {
	var out []heading
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		h, ok := n.(*ast.Heading)
		if !ok || h.Level > 3 {
			continue
		}
		id, _ := h.AttributeString("id")
		b, _ := id.([]byte)
		out = append(out, heading{ID: string(b), Text: plainText(h, src), Level: h.Level})
	}
	return out
}

// prepare rewrites the parsed document: callouts, table hints, inlined images.
func prepare(doc ast.Node, src []byte, lang locale, images *imageReader) error {
	return ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Blockquote:
			markCallout(n, src, lang)
		case *extast.Table:
			if class := densityClass(len(n.Alignments)); class != "" {
				n.SetAttributeString("class", []byte(class))
			}
		case *ast.Image:
			uri, err := images.dataURL(string(n.Destination))
			if err != nil {
				return ast.WalkStop, err
			}
			n.Destination = []byte(uri)
		}
		return ast.WalkContinue, nil
	})
}

// densityClass picks smaller type for tables with many columns.
func densityClass(columns int) string {
	switch {
	case columns >= 7:
		return "dense-2"
	case columns >= 5:
		return "dense-1"
	}
	return ""
}

var calloutPattern = regexp.MustCompile(`^\[!([A-Z]+)\][ \t]*(.*?)\s*$`)

// markCallout turns "> [!NOTE] Optional title" into a labelled box.
func markCallout(q *ast.Blockquote, src []byte, lang locale) {
	p, ok := q.FirstChild().(*ast.Paragraph)
	if !ok || p.Lines().Len() == 0 {
		return
	}
	first := p.Lines().At(0)
	m := calloutPattern.FindSubmatch(first.Value(src))
	if m == nil {
		return
	}
	kind := callout(strings.ToLower(string(m[1])))
	label, known := lang.callouts[kind]
	if !known {
		return
	}
	for c := p.FirstChild(); c != nil; {
		next := c.NextSibling()
		t, isText := c.(*ast.Text)
		p.RemoveChild(p, c)
		if isText && (t.SoftLineBreak() || t.HardLineBreak()) {
			break
		}
		c = next
	}
	title := ast.NewParagraph()
	title.SetAttributeString("class", []byte("callout-title"))
	title.AppendChild(title, ast.NewString([]byte(template.HTMLEscapeString(firstOf(string(m[2]), label)))))
	q.SetAttributeString("class", []byte("callout "+string(kind)))
	q.InsertBefore(q, p, title)
	if !p.HasChildren() {
		q.RemoveChild(q, p)
	}
}

func plainText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch n := n.(type) {
			case *ast.Text:
				b.Write(n.Value(src))
				if n.SoftLineBreak() {
					b.WriteByte(' ')
				}
			case *ast.String:
				b.Write(n.Value)
			}
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

var fontURL = regexp.MustCompile(`url\((fonts/[a-z0-9-]+\.woff2)\)`)

// stylesheet is the embedded CSS with its fonts inlined.
func stylesheet() (string, error) {
	css, err := assets.ReadFile("assets/style.css")
	if err != nil {
		return "", err
	}
	var errs []error
	out := fontURL.ReplaceAllStringFunc(string(css), func(m string) string {
		font, err := assets.ReadFile("assets/" + fontURL.FindStringSubmatch(m)[1])
		if err != nil {
			errs = append(errs, err)
		}
		return "url(data:font/woff2;base64," + base64.StdEncoding.EncodeToString(font) + ")"
	})
	return out, errors.Join(errs...)
}

// cssString quotes s for use as a CSS string inside a <style> element.
func cssString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		if r < 0x20 || strings.ContainsRune(`"\<>&`, r) {
			fmt.Fprintf(&b, `\%x `, r)
		} else {
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func firstOf(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
