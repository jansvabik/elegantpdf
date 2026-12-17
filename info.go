package elegantpdf

import "github.com/yuin/goldmark/ast"

// Info is what a document says about itself, read without typesetting it.
type Info struct {
	// Title is the title of the PDF: the front matter's title, else a leading
	// level 1 heading, else the first heading, else the word for "document"
	// in the document's language. It is never empty.
	Title string
	// Lang is the language the document is typeset in, such as "en" or "cs".
	Lang string
}

// Describe reads a document's title and language the way Render does, without
// Typst. It is cheap: the markdown is parsed but not converted.
func Describe(markdown []byte, opts Options) (Info, error) {
	if err := (&imageReader{budget: maxBytes(opts)}).spend(int64(len(markdown))); err != nil {
		return Info{}, err
	}
	fm, body, err := splitFrontMatter(markdown)
	if err != nil {
		return Info{}, err
	}
	lang := localeFor(firstOf(opts.Lang, fm.Lang, "en"))
	doc := parseMarkdown(body, lang)
	if fm.Title == "" {
		fm.Title = takeTitle(doc, body)
	}
	return Info{Title: pdfTitle(fm, doc, body, lang), Lang: lang.code}, nil
}

// maxBytes is the size limit of one document.
func maxBytes(opts Options) int64 {
	if opts.MaxBytes > 0 {
		return opts.MaxBytes
	}
	return DefaultMaxBytes
}

// pdfTitle is the document's title in the PDF's metadata, which accessible
// PDFs must have. fm.Title already holds a leading heading taken as the title.
func pdfTitle(fm frontMatter, doc ast.Node, body []byte, lang locale) string {
	return firstOf(fm.Title, firstHeading(doc, body), lang.untitled)
}
