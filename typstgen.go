package elegantpdf

import (
	"fmt"
	"net/url"
	"path"
	"strconv"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
	east "github.com/yuin/goldmark/extension/ast"
)

// typstWriter writes a parsed document as Typst markup that calls the
// functions of assets/typst/elegantpdf.typ. All text goes out as string
// literals (typstString); the writer itself only emits fixed syntax.
type typstWriter struct {
	b      strings.Builder
	src    []byte
	lang   locale
	images *imageReader

	pictures  map[string]string // image reference → the call that shows it
	files     map[string][]byte // images to add to the project
	anchors   map[string]bool   // heading ids that links may point to
	footnotes map[int]*east.Footnote
	noted     map[int]bool // footnotes already printed once
	level     int          // tag level of the last heading
	cell      bool         // inside a table cell
	numeric   bool         // inside a right-aligned table cell
}

func newTypstWriter(doc ast.Node, src []byte, lang locale, images *imageReader, titled bool) *typstWriter {
	w := &typstWriter{
		src: src, lang: lang, images: images,
		pictures: map[string]string{}, files: map[string][]byte{},
		anchors: map[string]bool{}, footnotes: map[int]*east.Footnote{}, noted: map[int]bool{},
	}
	if titled {
		w.level = 1 // the title is the level 1 heading
	}
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Heading:
			if id, ok := headingID(n); ok {
				w.anchors[id] = true
			}
		case *east.Footnote:
			w.footnotes[n.Index] = n
		}
		return ast.WalkContinue, nil
	})
	return w
}

func headingID(h *ast.Heading) (string, bool) {
	v, ok := h.AttributeString("id")
	if !ok {
		return "", false
	}
	b, ok := v.([]byte)
	return string(b), ok && len(b) > 0
}

func (w *typstWriter) raw(s string) { w.b.WriteString(s) }

// content writes [ ... ] around what fn writes.
func (w *typstWriter) content(fn func() error) error {
	w.raw("[")
	err := fn()
	w.raw("]")
	return err
}

// Blocks --------------------------------------------------------------------

// blocks writes the children of n, one block after another. At the top level
// running text is kept to a readable measure.
func (w *typstWriter) blocks(n ast.Node, top bool) error {
	first := true
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		if skippedBlock(c) {
			continue
		}
		if !first {
			w.raw("\n\n")
		}
		first = false
		if err := w.block(c, top); err != nil {
			return err
		}
	}
	return nil
}

func skippedBlock(n ast.Node) bool {
	switch n.(type) {
	case *ast.HTMLBlock, *east.FootnoteList:
		return true // raw HTML is never rendered; footnotes go to their pages
	}
	return false
}

func (w *typstWriter) block(n ast.Node, top bool) error {
	switch n := n.(type) {
	case *ast.Paragraph, *ast.TextBlock:
		return w.paragraph(n, top)
	case *ast.Heading:
		return w.heading(n)
	case *ast.ThematicBreak:
		w.raw("#rule()")
	case *ast.CodeBlock:
		w.codeBlock("", n)
	case *ast.FencedCodeBlock:
		w.codeBlock(string(n.Language(w.src)), n)
	case *ast.Blockquote:
		return w.quote(n)
	case *ast.List:
		return w.prose(top, func() error { return w.list(n) })
	case *east.Table:
		return w.table(n)
	case *east.DefinitionList:
		return w.prose(top, func() error { return w.definitions(n) })
	default:
		return fmt.Errorf("unexpected block %s", n.Kind())
	}
	return nil
}

// prose wraps top-level running text in the readable measure.
func (w *typstWriter) prose(top bool, fn func() error) error {
	if !top {
		return fn()
	}
	w.raw("#prose")
	return w.content(fn)
}

func (w *typstWriter) paragraph(n ast.Node, top bool) error {
	if img := onlyImage(n); img != nil {
		return w.picture(img)
	}
	if !top {
		return w.inlines(n)
	}
	if introduces(n.NextSibling()) {
		w.raw("#lead")
	} else {
		w.raw("#prose")
	}
	return w.content(func() error { return w.inlines(n) })
}

// onlyImage returns the image a paragraph consists of, if that is all it has.
func onlyImage(n ast.Node) *ast.Image {
	img, ok := n.FirstChild().(*ast.Image)
	if !ok || img.NextSibling() != nil {
		return nil
	}
	return img
}

// introduces says whether a paragraph before n should stay on n's page.
func introduces(n ast.Node) bool {
	switch n := n.(type) {
	case *east.Table:
		return true
	case *ast.Paragraph:
		return onlyImage(n) != nil
	}
	return false
}

func (w *typstWriter) heading(h *ast.Heading) error {
	// Tagged levels never skip one, as PDF/UA requires; the look follows the
	// markdown level.
	w.level = min(h.Level, w.level+1)
	id := "none"
	if v, ok := headingID(h); ok {
		id = typstString(v)
	}
	tight := ""
	if prev, ok := h.PreviousSibling().(*ast.Heading); ok && prev.Level == 2 && h.Level == 3 {
		tight = ", tight: true" // a level 3 heading right under a level 2 one
	}
	w.raw("#section(" + strconv.Itoa(h.Level) + ", " + strconv.Itoa(w.level) + ", " + id + tight + ")")
	return w.content(func() error { return w.inlines(h) })
}

func (w *typstWriter) codeBlock(lang string, n ast.Node) {
	var b strings.Builder
	lines := n.Lines()
	for i := range lines.Len() {
		seg := lines.At(i)
		b.Write(seg.Value(w.src))
	}
	w.raw("#codeblock(" + typstLanguage(lang) + ", " + typstString(strings.TrimRight(b.String(), "\n")) + ")")
}

func (w *typstWriter) quote(q *ast.Blockquote) error {
	if kind, title, ok := takeCallout(q, w.src, w.lang); ok {
		w.raw("#callout(" + typstString(string(kind)) + ", ")
		if err := w.content(func() error { return w.inlineMarkdown(title) }); err != nil {
			return err
		}
		w.raw(")")
	} else {
		w.raw("#quote(block: true)")
	}
	return w.content(func() error { return w.blocks(q, false) })
}

func (w *typstWriter) list(l *ast.List) error {
	tight := strconv.FormatBool(l.IsTight)
	if isTaskList(l) {
		w.raw("#checklist(" + tight)
		for item := l.FirstChild(); item != nil; item = item.NextSibling() {
			w.raw(", (" + taskState(item) + ", ")
			if err := w.content(func() error { return w.blocks(item, false) }); err != nil {
				return err
			}
			w.raw(")")
		}
		w.raw(")")
		return nil
	}
	if l.IsOrdered() {
		w.raw("#enum(start: " + strconv.Itoa(l.Start) + ", tight: " + tight)
	} else {
		w.raw("#list(tight: " + tight)
	}
	for item := l.FirstChild(); item != nil; item = item.NextSibling() {
		w.raw(", ")
		if err := w.content(func() error { return w.blocks(item, false) }); err != nil {
			return err
		}
	}
	w.raw(")")
	return nil
}

func taskBox(item ast.Node) *east.TaskCheckBox {
	if first := item.FirstChild(); first != nil {
		box, _ := first.FirstChild().(*east.TaskCheckBox)
		return box
	}
	return nil
}

func isTaskList(l *ast.List) bool {
	if l.IsOrdered() {
		return false
	}
	for item := l.FirstChild(); item != nil; item = item.NextSibling() {
		if taskBox(item) != nil {
			return true
		}
	}
	return false
}

func taskState(item ast.Node) string {
	if box := taskBox(item); box != nil {
		return strconv.FormatBool(box.IsChecked)
	}
	return "none"
}

func (w *typstWriter) table(t *east.Table) error {
	w.raw("#data-table((")
	for _, a := range t.Alignments {
		switch a {
		case east.AlignRight:
			w.raw("right, ")
		case east.AlignCenter:
			w.raw("center, ")
		default:
			w.raw("left, ")
		}
	}
	w.raw("), ")
	// goldmark always puts the header row first.
	if err := w.row(t.FirstChild(), t.Alignments); err != nil {
		return err
	}
	w.raw(", (")
	for r := t.FirstChild().NextSibling(); r != nil; r = r.NextSibling() {
		if err := w.row(r, t.Alignments); err != nil {
			return err
		}
		w.raw(", ")
	}
	w.raw("), dense: " + strconv.Itoa(density(len(t.Alignments))) + ")")
	return nil
}

// row writes the cells of one table row as an array of content.
func (w *typstWriter) row(r ast.Node, aligns []east.Alignment) error {
	w.raw("(")
	i := 0
	for c := r.FirstChild(); c != nil; c = c.NextSibling() {
		w.numeric = i < len(aligns) && aligns[i] == east.AlignRight
		w.cell = true
		err := w.content(func() error { return w.inlines(c) })
		w.numeric, w.cell = false, false
		if err != nil {
			return err
		}
		w.raw(", ")
		i++
	}
	w.raw(")")
	return nil
}

// density picks smaller type for tables with many columns.
func density(columns int) int {
	switch {
	case columns >= 7:
		return 2
	case columns >= 5:
		return 1
	}
	return 0
}

func (w *typstWriter) definitions(l *east.DefinitionList) error {
	w.raw("#terms(")
	for n := l.FirstChild(); n != nil; {
		// One item: the terms in a row, then the descriptions that follow.
		w.raw("terms.item([")
		first := true
		for ; n != nil; n = n.NextSibling() {
			term, ok := n.(*east.DefinitionTerm)
			if !ok {
				break
			}
			if !first {
				w.raw("#linebreak()")
			}
			first = false
			if err := w.inlines(term); err != nil {
				return err
			}
		}
		w.raw("], [")
		first = true
		for ; n != nil; n = n.NextSibling() {
			desc, ok := n.(*east.DefinitionDescription)
			if !ok {
				break
			}
			if !first {
				w.raw("\n\n")
			}
			first = false
			if err := w.blocks(desc, false); err != nil {
				return err
			}
		}
		w.raw("]), ")
	}
	w.raw(")")
	return nil
}

func (w *typstWriter) picture(img *ast.Image) error {
	ref := string(img.Destination)
	args, ok := w.pictures[ref]
	if !ok {
		p, err := w.images.load(ref)
		if err != nil {
			return err
		}
		name := "images/" + strconv.Itoa(len(w.pictures)+1) + "." + p.ext
		w.files[name] = p.data
		args = typstString(name)
		if p.width > 0 {
			// As a browser shows it: 96 pixels per inch, 0.75 pt per pixel.
			args += ", width: " + strconv.FormatFloat(float64(p.width)*0.75, 'f', -1, 64) + "pt"
		}
		w.pictures[ref] = args
	}
	// Accessible PDFs need a text alternative; the file name is the last resort.
	alt := firstOf(strings.TrimSpace(plainText(img, w.src)), strings.TrimSuffix(path.Base(ref), path.Ext(ref)))
	w.raw("#picture(" + args + ", alt: " + typstString(alt) + ")")
	return nil
}

// Inline text ---------------------------------------------------------------

// inlines writes the inline children of n. Neighbouring pieces of text are
// joined first, so the typographic rules see whole phrases.
func (w *typstWriter) inlines(n ast.Node) error {
	var pending strings.Builder
	flush := func() {
		if pending.Len() > 0 {
			w.text(pending.String())
			pending.Reset()
		}
	}
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		switch c := c.(type) {
		case *ast.Text:
			pending.Write(textValue(c, w.src))
			switch {
			case c.HardLineBreak():
				flush()
				w.raw("#linebreak()")
			case c.SoftLineBreak():
				pending.WriteByte(' ')
			}
			continue
		case *ast.String:
			pending.Write(c.Value)
			continue
		}
		flush()
		if err := w.inline(c); err != nil {
			return err
		}
	}
	flush()
	return nil
}

func (w *typstWriter) inline(n ast.Node) error {
	switch n := n.(type) {
	case *ast.Emphasis:
		if n.Level >= 2 {
			w.raw("#strong")
		} else {
			w.raw("#emph")
		}
		return w.content(func() error { return w.inlines(n) })
	case *east.Strikethrough:
		w.raw("#strike")
		return w.content(func() error { return w.inlines(n) })
	case *ast.CodeSpan:
		w.raw("#raw(" + typstString(plainText(n, w.src)) + ")")
	case *ast.Link:
		return w.link(string(n.Destination), func() error { return w.inlines(n) })
	case *ast.AutoLink:
		label := string(n.Label(w.src))
		dest := string(n.URL(w.src))
		if n.AutoLinkType == ast.AutoLinkEmail && !strings.HasPrefix(strings.ToLower(dest), "mailto:") {
			dest = "mailto:" + dest
		}
		return w.link(dest, func() error { w.text(label); return nil })
	case *ast.Image:
		return w.picture(n)
	case *east.FootnoteLink:
		return w.footnote(n.Index)
	case *ast.RawHTML, *east.TaskCheckBox, *east.FootnoteBacklink:
		// Raw HTML is never rendered; task boxes are drawn by the list.
	default:
		return w.inlines(n)
	}
	return nil
}

// inlineMarkdown writes a line of markdown that is not part of the document's
// tree, such as a callout's title: its quotes curl and **bold** works.
func (w *typstWriter) inlineMarkdown(s string) error {
	src := []byte(s)
	p, ok := parseMarkdown(src, w.lang).FirstChild().(*ast.Paragraph)
	if !ok {
		w.text(s) // "# x" or "- x": not one line of text
		return nil
	}
	outer := w.src
	w.src = src
	defer func() { w.src = outer }()
	return w.inlines(p)
}

// link writes a link to a web address or to a heading of the document. Any
// other target, such as javascript: or a local file, leaves only the text.
func (w *typstWriter) link(dest string, body func() error) error {
	target := ""
	if id, ok := strings.CutPrefix(dest, "#"); ok {
		if w.anchors[id] {
			target = "label(" + typstString(id) + ")"
		}
	} else if u, err := url.Parse(dest); err == nil {
		switch strings.ToLower(u.Scheme) {
		case "http", "https", "mailto", "tel":
			target = typstString(dest)
		}
	}
	if target == "" {
		return body()
	}
	w.raw("#link(" + target + ")")
	return w.content(body)
}

// footnote prints a note at the foot of the page. A note referred to again
// points back to the first one.
func (w *typstWriter) footnote(index int) error {
	fn, ok := w.footnotes[index]
	if !ok {
		return nil
	}
	label := typstString("elegantpdf:fn:" + strconv.Itoa(index))
	if w.noted[index] {
		w.raw("#footnote(label(" + label + "))")
		return nil
	}
	w.noted[index] = true
	w.raw("#footnote")
	if err := w.content(func() error { return w.blocks(fn, false) }); err != nil {
		return err
	}
	w.raw("#label(" + label + ")")
	return nil
}

// text writes running text with the language's typographic rules: bound
// spaces, words kept whole at their hyphen, and in number columns, digit
// separators that line up.
func (w *typstWriter) text(s string) {
	s = printable(s)
	if s == "" {
		return
	}
	for _, part := range splitKeeps(w.lang.bind(s), w.cell) {
		switch {
		case part.keep:
			w.raw("#keep(" + typstString(part.text) + ")")
		case w.numeric:
			w.separators(part.text)
		default:
			w.raw("#" + typstString(part.text))
		}
	}
}

// printable drops control characters, which mean nothing on a page and have
// no glyph, and turns other line and paragraph separators into spaces.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t' || r == '\n' || r == '\u2028' || r == '\u2029':
			return ' '
		case unicode.IsControl(r):
			return -1
		}
		return r
	}, s)
}

func (w *typstWriter) separators(s string) {
	last := 0
	for _, m := range separator.FindAllStringSubmatchIndex(s, -1) {
		// m[4]:m[5] is the separator between two digits.
		w.raw("#" + typstString(s[last:m[4]]))
		w.raw("#sep(" + typstString(s[m[4]:m[5]]) + ")")
		last = m[5]
	}
	w.raw("#" + typstString(s[last:]))
}
