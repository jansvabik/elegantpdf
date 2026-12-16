package elegantpdf

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/extension"
	"golang.org/x/net/html"
)

const nbsp = "\u00a0"

// callout is a kind of labelled box, written "> [!NOTE]". The value is also its
// CSS class.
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
	callouts map[callout]string
	quotes   extension.TypographicSubstitutions
	// bindPrepositions keeps one-letter words off the end of a line, as Czech
	// and Slovak typography requires.
	bindPrepositions bool
}

func localeFor(code string) locale {
	base, _, _ := strings.Cut(strings.ToLower(code), "-")
	switch base {
	case "cs", "sk":
		l := locale{
			code: base, contents: "Obsah", bindPrepositions: true,
			callouts: map[callout]string{calloutNote: "Poznámka", calloutTip: "Tip", calloutImportant: "Důležité", calloutWarning: "Pozor", calloutCaution: "Riziko"},
			quotes:   quotes("„", "“", "‚", "‘"),
		}
		if base == "sk" {
			l.callouts[calloutImportant] = "Dôležité"
		}
		return l
	default:
		return locale{
			code: base, contents: "Contents",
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
	longWord  = regexp.MustCompile(`[^\s<>]{25,}`)
	breakable = regexp.MustCompile(`([/._?=-]|&amp;)`)
)

// bindHTML applies bind to the text of an HTML fragment, leaving code alone. In
// table cells it also lets long addresses wrap and marks number separators.
func (l locale) bindHTML(src []byte) string {
	var out bytes.Buffer
	z := html.NewTokenizer(bytes.NewReader(src))
	code, cell, numeric := 0, false, false
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			return out.String()
		}
		raw := string(z.Raw())
		switch kind {
		case html.TextToken:
			if code == 0 {
				// A style, not an invisible character, so copied text stays clean.
				raw = letterHyphen.ReplaceAllString(l.bind(raw), `$1<span class="keep">$2</span>`)
			}
			if cell {
				raw = longWord.ReplaceAllStringFunc(raw, func(w string) string {
					return breakable.ReplaceAllString(w, "$1<wbr>")
				})
			}
			if numeric {
				raw = separator.ReplaceAllString(raw, `$1<i class="sep">$2</i>$3`)
			}
		case html.StartTagToken, html.EndTagToken:
			name, _ := z.TagName()
			start := kind == html.StartTagToken
			switch string(name) {
			case "code", "pre":
				if start {
					code++
				} else {
					code--
				}
			case "td":
				cell = start
				numeric = start && strings.Contains(raw, "text-align:right")
			}
		}
		out.WriteString(raw)
	}
}
