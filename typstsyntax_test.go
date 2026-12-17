package elegantpdf

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTypstString(t *testing.T) {
	tests := map[string]string{
		"plain":           `"plain"`,
		`a "quote"`:       `"a \"quote\""`,
		`back\slash`:      `"back\\slash"`,
		"tab\tnew\nline":  `"tab\tnew\nline"`,
		"nul\x00":         `"nul\u{fffd}"`,
		"bell\x07":        `"bell\u{7}"`,
		"bad\xffutf":      `"bad\u{fffd}utf"`,
		"sep\u2028":       `"sep\u{2028}"`,
		"#eval(x) $m$ @r": `"#eval(x) $m$ @r"`,
	}
	for in, want := range tests {
		if got := typstString(in); got != want {
			t.Errorf("typstString(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestTypstLanguage(t *testing.T) {
	for in, want := range map[string]string{
		"Go": `"go"`, "c++": `"c++"`, "objective-c": `"objective-c"`,
		"": "none", `go"`: "none", "a b": "none", strings.Repeat("x", 33): "none",
	} {
		if got := typstLanguage(in); got != want {
			t.Errorf("typstLanguage(%q) = %s, want %s", in, got, want)
		}
	}
}

// unquote reads a literal the way Typst does, for the escapes typstString uses.
func unquote(t *testing.T, lit string) string {
	t.Helper()
	if len(lit) < 2 || lit[0] != '"' || lit[len(lit)-1] != '"' {
		t.Fatalf("not a literal: %s", lit)
	}
	var b strings.Builder
	s := lit[1 : len(lit)-1]
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"':
			t.Fatalf("unescaped quote in %s", lit)
		case c != '\\':
			b.WriteByte(c)
		case i+1 >= len(s):
			t.Fatalf("dangling backslash in %s", lit)
		default:
			i++
			switch s[i] {
			case '\\', '"':
				b.WriteByte(s[i])
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'u':
				end := strings.IndexByte(s[i:], '}')
				if end < 0 || s[i+1] != '{' {
					t.Fatalf("bad escape in %s", lit)
				}
				r, err := strconv.ParseInt(s[i+2:i+end], 16, 32)
				if err != nil {
					t.Fatalf("bad escape in %s", lit)
				}
				b.WriteRune(rune(r))
				i += end
			default:
				t.Fatalf("unknown escape \\%c in %s", s[i], lit)
			}
		}
	}
	return b.String()
}

func FuzzTypstString(f *testing.F) {
	for _, s := range []string{"", `"`, `\`, "\x00", "\xff", "\xff\xfe", "a\u2028b", "\r\n", `\u{41}`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		lit := typstString(s)
		// Each invalid byte and each NUL becomes one replacement character.
		var want strings.Builder
		for i := 0; i < len(s); {
			r, size := utf8.DecodeRuneInString(s[i:])
			if r == 0 {
				r = utf8.RuneError
			}
			want.WriteRune(r)
			i += size
		}
		if got := unquote(t, lit); got != want.String() {
			t.Errorf("%q came back as %q", want.String(), got)
		}
		if !utf8.ValidString(lit) {
			t.Error("the literal is not valid UTF-8")
		}
	})
}
