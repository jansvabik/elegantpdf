package elegantpdf

import (
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// parseMarkdown reads a document body into goldmark's tree. Raw HTML stays in
// the tree as HTML nodes, which the Typst writer skips.
func parseMarkdown(body []byte, lang locale) ast.Node {
	md := goldmark.New(
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithExtensions(
			extension.GFM,
			extension.Footnote,
			extension.DefinitionList,
			extension.NewTypographer(extension.WithTypographicSubstitutions(lang.quotes)),
		),
	)
	return md.Parser().Parse(text.NewReader(body))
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

// hasContents says whether a table of contents would list anything: it shows
// the top-level headings down to level 3.
func hasContents(doc ast.Node) bool {
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		if h, ok := n.(*ast.Heading); ok && h.Level <= 3 {
			return true
		}
	}
	return false
}

// firstHeading is the text of the first heading, the fallback title that
// accessible PDFs require.
func firstHeading(doc ast.Node, src []byte) string {
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		if h, ok := n.(*ast.Heading); ok {
			return plainText(h, src)
		}
	}
	return ""
}

var calloutPattern = regexp.MustCompile(`^\[!([A-Z]+)\][ \t]*(.*?)\s*$`)

// takeCallout recognises "> [!NOTE] Optional title". It removes the marker
// line from the quote and returns the kind and the title to show.
func takeCallout(q *ast.Blockquote, src []byte, lang locale) (kind callout, title string, ok bool) {
	p, isPara := q.FirstChild().(*ast.Paragraph)
	if !isPara || p.Lines().Len() == 0 {
		return "", "", false
	}
	first := p.Lines().At(0)
	m := calloutPattern.FindSubmatch(first.Value(src))
	if m == nil {
		return "", "", false
	}
	kind = callout(strings.ToLower(string(m[1])))
	label, known := lang.callouts[kind]
	if !known {
		return "", "", false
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
	if !p.HasChildren() {
		q.RemoveChild(q, p)
	}
	return kind, firstOf(string(m[2]), label), true
}

// plainText is the text of a node without its formatting.
func plainText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch n := n.(type) {
			case *ast.Text:
				b.Write(textValue(n, src))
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

// textValue is a text node's text as written, with Markdown's backslash
// escapes resolved ("s\\.r\\.o\\." is "s.r.o."); goldmark keeps the
// backslashes in the source it points to. In code they mean themselves.
func textValue(n *ast.Text, src []byte) []byte {
	if _, code := n.Parent().(*ast.CodeSpan); code {
		return n.Value(src)
	}
	return util.UnescapePunctuations(n.Value(src))
}

func firstOf(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
