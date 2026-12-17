package elegantpdf

import (
	"regexp"
	"strings"

	"github.com/yuin/goldmark/extension"
)

const nbsp = "\u00a0"

// callout is a kind of labelled box, written "> [!NOTE]". The value names its
// tone in the Typst design.
type callout string

const (
	calloutNote      callout = "note"
	calloutTip       callout = "tip"
	calloutImportant callout = "important"
	calloutWarning   callout = "warning"
	calloutCaution   callout = "caution"
)

// locale holds the typographic rules and built-in labels of one language.
type locale struct {
	code     string
	contents string
	untitled string // a title for documents that have none
	// done and open say a task's state to screen readers.
	done, open string
	callouts   map[callout]string
	quotes     extension.TypographicSubstitutions
	// bindPrepositions keeps one-letter words off the end of a line, as Czech
	// and Slovak typography requires.
	bindPrepositions bool
}

func localeFor(code string) locale {
	base, _, _ := strings.Cut(strings.ToLower(code), "-")
	switch base {
	case "cs", "sk":
		l := locale{
			code: base, contents: "Obsah", untitled: "Dokument", done: "Splněno", open: "Nesplněno", bindPrepositions: true,
			callouts: map[callout]string{calloutNote: "Poznámka", calloutTip: "Tip", calloutImportant: "Důležité", calloutWarning: "Pozor", calloutCaution: "Riziko"},
			quotes:   quotes("„", "“", "‚", "‘"),
		}
		if base == "sk" {
			l.callouts[calloutImportant] = "Dôležité"
			l.done, l.open = "Splnené", "Nesplnené"
		}
		return l
	default:
		return locale{
			code: base, contents: "Contents", untitled: "Document", done: "Done", open: "Not done",
			callouts: map[callout]string{calloutNote: "Note", calloutTip: "Tip", calloutImportant: "Important", calloutWarning: "Warning", calloutCaution: "Caution"},
			quotes:   quotes("“", "”", "‘", "’"),
		}
	}
}

func quotes(openDouble, closeDouble, openSingle, closeSingle string) extension.TypographicSubstitutions {
	return extension.TypographicSubstitutions{
		extension.LeftDoubleQuote:  []byte(openDouble),
		extension.RightDoubleQuote: []byte(closeDouble),
		extension.LeftSingleQuote:  []byte(openSingle),
		extension.RightSingleQuote: []byte(closeSingle),
		// bind sets apostrophes. goldmark's rule also matches the opening
		// quote of any word starting with t, e, n or l.
		extension.Apostrophe: nil,
		extension.EnDash:     []byte("–"),
		extension.EmDash:     []byte("—"),
		extension.Ellipsis:   []byte("…"),
	}
}

var (
	// A number stays with what follows it: 1 250, 18. 12. 2026, 5 %, 100 Kč.
	afterNumber = regexp.MustCompile(`(\d\.?) (\d|%|‰|°|[$€£]|Kč|USD\b|EUR\b|CZK\b|h\b|min\b|s\b|ms\b|km\b|m\b|cm\b|mm\b|kg\b|g\b|[kMGT]B\b)`)
	oneLetter   = regexp.MustCompile(`(^|[\s\x{00a0}(„])([KkSsVvZzOoUuAaIi]) `)
	beforeDash  = regexp.MustCompile(` ([–—]) `)
	// e-mail, X-ray: a single letter is not left behind at the hyphen.
	letterHyphen = regexp.MustCompile(`(^|[\s\x{00a0}(„“])(\p{L}-\p{L}+)`)
	// An apostrophe stands inside a word; a few English words start with one.
	apostrophe        = regexp.MustCompile(`([\p{L}\d])'(\p{L})`)
	leadingApostrophe = regexp.MustCompile(`‘(twas|tis|em|til|\d\ds)\b`)
)

// bind sets apostrophes and replaces ordinary spaces with non-breaking ones
// where a line must not end.
func (l locale) bind(s string) string {
	s = apostrophe.ReplaceAllString(s, "$1’$2")
	s = leadingApostrophe.ReplaceAllString(s, "’$1")
	// Twice, because matches share characters ("18. 12. 2026", "a v domě").
	for range 2 {
		s = afterNumber.ReplaceAllString(s, "$1"+nbsp+"$2")
		if l.bindPrepositions {
			s = oneLetter.ReplaceAllString(s, "$1$2"+nbsp)
		}
	}
	return beforeDash.ReplaceAllString(s, nbsp+"$1 ")
}

var (
	separator = regexp.MustCompile(`(\d)([.,])(\d)`)
	longWord  = regexp.MustCompile(`[^\s]{25,}`)
	breakable = regexp.MustCompile(`[/._?=&-]`)
)

// piece is a run of text; a kept piece never breaks across lines.
type piece struct {
	text string
	keep bool
}

// splitKeeps marks the words that must stay whole: e-mail, X-ray. In table
// cells it also cuts long words, such as addresses, into kept pieces that end
// after a slash, dot or similar, so a line can break between them. Breaking
// between pieces adds no characters, so copied text stays clean.
func splitKeeps(s string, cell bool) []piece {
	var out []piece
	add := func(text string, keep bool) {
		if text != "" {
			out = append(out, piece{text, keep})
		}
	}
	plain := func(text string) {
		if !cell {
			add(text, false)
			return
		}
		last := 0
		for _, m := range longWord.FindAllStringIndex(text, -1) {
			add(text[last:m[0]], false)
			word, start := text[m[0]:m[1]], 0
			for _, b := range breakable.FindAllStringIndex(word, -1) {
				add(word[start:b[1]], true)
				start = b[1]
			}
			add(word[start:], true)
			last = m[1]
		}
		add(text[last:], false)
	}
	last := 0
	for _, m := range letterHyphen.FindAllStringSubmatchIndex(s, -1) {
		// m[4]:m[5] is the hyphenated word, after its leading space.
		plain(s[last:m[4]])
		add(s[m[4]:m[5]], true)
		last = m[5]
	}
	plain(s[last:])
	return out
}
