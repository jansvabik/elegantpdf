package elegantpdf

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// typstString quotes s as a Typst string literal. Document text only ever
// reaches Typst this way, so no input can become markup or code.
func typstString(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('"')
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		switch {
		case r == utf8.RuneError && size <= 1:
			b.WriteString(`\u{fffd}`) // invalid UTF-8
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == 0:
			b.WriteString(`\u{fffd}`)
		case unicode.IsControl(r) || r == ' ' || r == ' ':
			b.WriteString(`\u{` + strconv.FormatInt(int64(r), 16) + `}`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

var codeLanguage = regexp.MustCompile(`^[A-Za-z0-9_+#.-]{1,32}$`)

// typstLanguage is a fenced block's language as Typst code, or none when the
// info string is not a plain language name.
func typstLanguage(lang string) string {
	if !codeLanguage.MatchString(lang) {
		return "none"
	}
	return typstString(strings.ToLower(lang))
}
