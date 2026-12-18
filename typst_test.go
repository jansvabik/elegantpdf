package elegantpdf

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

// project converts src and returns main.typ and meta.json.
func project(t testing.TB, src string, opts Options) (string, meta) {
	t.Helper()
	p, err := Typst([]byte(src), opts)
	if err != nil {
		t.Fatal(err)
	}
	var m meta
	if err := json.Unmarshal(p.Files[metaFile], &m); err != nil {
		t.Fatal(err)
	}
	return string(p.Files[MainFile]), m
}

func TestTypst(t *testing.T) {
	tests := []struct {
		name, src string
		opts      Options
		want      string
		not       string
	}{
		{name: "paragraph", src: "Hello", want: `#prose[#"Hello"]`},
		{name: "formatting", src: "**a** *b* ~~c~~ `d`", want: `#strong[#"a"]#" "#emph[#"b"]#" "#strike[#"c"]#" "#raw("d")`},
		{name: "raw HTML is dropped", src: "a\n\n<script>alert(1)</script>\n\n<b>x</b> <img src=x>", not: `alert`},
		{name: "unsafe links leave only their text", src: "[x](javascript:alert(1))", want: `#prose[#"x"]`, not: `javascript`},
		{name: "local files are not linked", src: "[x](notes.md)", want: `#prose[#"x"]`},
		{name: "web links", src: "[x](https://example.com/?a=1&b=\"2\")", want: `#link("https://example.com/?a=1&b=\"2\"")[#"x"]`},
		{name: "links to headings", src: "## Part one\n\n[see](#part-one)", want: `#link(label("part-one"))[#"see"]`},
		{name: "links to missing headings", src: "[see](#nowhere)", want: `#prose[#"see"]`},
		{name: "headings never skip a tagged level", src: "# T\n\n#### Deep\n\n## Back", want: `#section(4, 2, "deep")[#"Deep"]`},
		{name: "headings without a title start at 1", src: "Text\n\n### Low", want: `#section(3, 1, "low")[#"Low"]`},
		{name: "a level 3 under a level 2 sits close", src: "## A\n### B", want: `#section(3, 2, "b", tight: true)`},
		{name: "callout with default label", src: "> [!WARNING]\n> Careful", opts: Options{Lang: "cs"}, want: `#callout("warning", [#"Pozor"])[#"Careful"]`, not: `[!`},
		{name: "callout with own title", src: "> [!NOTE] My \"title\"\n> Text", want: `#callout("note", [#"My “title”"])`},
		{name: "callout title with formatting", src: "> [!TIP] A **bold** idea\n> Text", want: `#callout("tip", [#"A "#strong[#"bold"]#" idea"])`},
		{name: "callout title that looks like a list", src: "> [!TIP] - item\n> Text", want: `#callout("tip", [#"- item"])`},
		{name: "callout keeps formatting", src: "> [!NOTE]\n> Some **bold**", want: `#"Some "#strong[#"bold"]`},
		{name: "unknown callout stays a quote", src: "> [!DANGER]\n> Text", want: `#quote(block: true)[#"[!DANGER] Text"]`},
		{name: "Czech quotes", src: `"ahoj"`, opts: Options{Lang: "cs"}, want: `#"„ahoj“"`},
		{name: "apostrophes", src: "It's the '90s, 'twas Alice's", want: "It’s the ’90s, ’twas Alice’s"},
		{name: "e-mail never breaks after e", src: "an e-mail", want: `#"an "#keep("e-mail")`},
		{name: "Czech prepositions", src: "dům v lese a u vody", opts: Options{Lang: "cs"}, want: "dům v lese a u vody"},
		{name: "numbers stay whole", src: "1 250 000 Kč", want: "1 250 000 Kč"},
		{name: "code is left alone", src: "`v lese 5 %`", opts: Options{Lang: "cs"}, want: `#raw("v lese 5 %")`},
		{name: "code block", src: "```go\nfunc() {}\n```", want: `#codeblock("go", "func() {}")`},
		{name: "odd languages are not passed on", src: "```go\" + x\ny\n```", want: `#codeblock(none, "y")`},
		{name: "indented code", src: "    a\n    b", want: `#codeblock(none, "a\nb")`},
		{name: "lists", src: "- a\n- b\n\n3. c", want: `#prose[#list(tight: true, [#"a"], [#"b"])]`},
		{name: "numbered lists keep their start", src: "3. c", want: `#enum(start: 3, tight: true, [#"c"])`},
		{name: "task lists", src: "- [x] done\n- [ ] open\n- plain", want: `#checklist(true, (true, [#"done"]), (false, [#"open"]), (none, [#"plain"]))`},
		{name: "definitions", src: "Term\n: Its meaning.", want: `#terms(terms.item([#"Term"], [#"Its meaning."]), )`},
		{name: "small table", src: "|a|b|\n|-|-:|\n|1|2,5|", want: `#data-table((left, right, ), ([#"a"], [#"b"], ), (([#"1"], [#"2"#sep(",")#"5"], ), ), dense: 0)`},
		{name: "wide table gets smaller type", src: "|a|b|c|d|e|f|g|\n|-|-|-|-|-|-|-|\n|1|2|3|4|5|6|7|", want: `dense: 2)`},
		{name: "long words in tables can wrap", src: "|a|\n|-|\n|example.com/a-long-path/to-something|", want: `#keep("example.")#keep("com/")#keep("a-")`},
		{name: "a sentence before a table stays with it", src: "Look:\n\n|a|\n|-|\n|1|", want: `#lead[#"Look:"]`},
		{name: "footnotes", src: "a[^1] b[^1]\n\n[^1]: Note.", want: `#footnote[#"Note."]#label("elegantpdf:fn:1")#" b"#footnote(label("elegantpdf:fn:1"))`},
		{name: "escaped punctuation is literal", src: "s\\.r\\.o\\. \\*a\\* \\[b\\] 1\\. \\# \\_c\\_", want: `#"s.r.o. *a* [b] 1. # _c_"`},
		{name: "escapes in tables", src: "|a|\n|-|\n|p\\|q|", want: `[#"p|q"]`},
		{name: "escapes in code stay", src: "`a\\.b`", want: `#raw("a\\.b")`},
		{name: "hard line break", src: "a\\\nb", want: `#"a"#linebreak()#"b"`},
		{name: "control characters are dropped", src: "a\x07b\u2028c", want: `#"ab c"`},
		{name: "rule", src: "a\n\n***\n\nb", want: "#rule()"},
		{name: "images", src: "![Logo](./img/a.svg)", opts: Options{Assets: fstest.MapFS{"img/a.svg": {Data: []byte("<svg/>")}}}, want: `#picture("images/1.svg", alt: "Logo")`},
		{name: "pixel images get a browser's size", src: "![](a.png)", opts: Options{Assets: os.DirFS("testdata")}, want: `#picture("images/1.png", width: 48pt, alt: "a")`},
		{name: "an image used twice is stored once", src: "![a](logo.svg) ![b](logo.svg)", opts: Options{Assets: os.DirFS("testdata")}, want: `#picture("images/1.svg", alt: "b")`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := project(t, tt.src, tt.opts)
			if !strings.Contains(got, tt.want) {
				t.Errorf("missing %s in:\n%s", tt.want, got)
			}
			if tt.not != "" && strings.Contains(got, tt.not) {
				t.Errorf("unexpected %s in:\n%s", tt.not, got)
			}
		})
	}
}

func TestTypstMeta(t *testing.T) {
	tests := []struct {
		name, src string
		opts      Options
		want      meta
	}{
		{name: "first heading becomes the title", src: "# Hello\n\ntext", want: meta{Title: "Hello", DocumentTitle: "Hello", Footer: "Hello"}},
		{name: "front matter title wins", src: "---\ntitle: A\n---\n# B", want: meta{Title: "A", DocumentTitle: "A", Footer: "A"}},
		{name: "a leading rule is not front matter", src: "---\n\ntext", want: meta{DocumentTitle: "Document"}},
		{name: "CRLF and BOM", src: "\ufeff---\r\ntitle: T\r\n---\r\ntext\r\n", want: meta{Title: "T", DocumentTitle: "T", Footer: "T"}},
		{name: "untitled documents use their first heading", src: "text\n\n## Part", want: meta{DocumentTitle: "Part"}},
		{name: "apostrophe in the title", src: "---\ntitle: The children's corner\n---\n", want: meta{Title: "The children’s corner", DocumentTitle: "The children's corner", Footer: "The children's corner"}},
		{name: "meta keeps its order", src: "---\ntitle: T\nmeta:\n  Zeta: 1\n  Alpha: 2\n---\n", want: meta{Title: "T", DocumentTitle: "T", Footer: "T", Fields: [][2]string{{"Zeta", "1"}, {"Alpha", "2"}}}},
		{name: "contents only with headings", src: "---\ntoc: true\n---\ntext", want: meta{DocumentTitle: "Document"}},
		{name: "contents", src: "## One", opts: Options{TOC: true}, want: meta{DocumentTitle: "One", TOC: true}},
		{name: "options win", src: "---\nlang: en\naccent: '#000000'\n---\n", opts: Options{Lang: "cs-CZ", Accent: "#0f6b5c"}, want: meta{Lang: "cs", Accent: "#0f6b5c", DocumentTitle: "Dokument"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, got := project(t, tt.src, tt.opts)
			want := tt.want
			want.Lang = firstOf(want.Lang, "en")
			want.Accent = firstOf(want.Accent, defaultAccent)
			want.Labels = got.Labels
			if want.Fields == nil {
				want.Fields = [][2]string{}
			}
			gotJSON, _ := json.Marshal(got)
			wantJSON, _ := json.Marshal(want)
			if !bytes.Equal(gotJSON, wantJSON) {
				t.Errorf("got  %s\nwant %s", gotJSON, wantJSON)
			}
		})
	}
}

func TestTypstRefuses(t *testing.T) {
	dir := os.DirFS("testdata")
	broken := fstest.MapFS{
		"cut.png":  {Data: []byte("\x89PNG\r\n\x1a\n\x00\x00")},
		"bad.svg":  {Data: []byte("<svg><g></svg>")},
		"html.svg": {Data: []byte("<html></html>")},
		"link.svg": {Data: []byte(`<svg xmlns:x="http://www.w3.org/1999/xlink"><image x:href="photo.png"/></svg>`)},
	}
	tests := map[string]struct {
		src  string
		opts Options
		want error
		text string
	}{
		"unknown front matter key": {"---\ntitel: x\n---\n", Options{}, ErrInvalidDocument, "titel"},
		"bad accent":               {"---\naccent: 'red;}'\n---\n", Options{}, ErrInvalidDocument, "accent"},
		"remote image":             {"![](https://example.com/a.png)", Options{Assets: dir}, ErrInvalidDocument, "only local"},
		"data image":               {"![](data:image/png;base64,AAAA)", Options{Assets: dir}, ErrInvalidDocument, "only local"},
		"image without assets":     {"![](logo.svg)", Options{}, ErrInvalidDocument, "no folder"},
		"image outside the folder": {"![](../secret.png)", Options{Assets: dir}, ErrInvalidDocument, "inside"},
		"missing image":            {"![](nope.png)", Options{Assets: dir}, fs.ErrNotExist, "nope.png"},
		"not an image":             {"![](showcase.md)", Options{Assets: dir}, ErrInvalidDocument, "unsupported type"},
		"damaged image":            {"![](cut.png)", Options{Assets: broken}, ErrInvalidDocument, "damaged"},
		"damaged SVG":              {"![](bad.svg)", Options{Assets: broken}, ErrInvalidDocument, "damaged SVG"},
		"SVG that is not one":      {"![](html.svg)", Options{Assets: broken}, ErrInvalidDocument, "not an SVG"},
		"SVG linking a file":       {"![](link.svg)", Options{Assets: broken}, ErrInvalidDocument, "embed its images"},
		"markdown over the limit":  {"12345", Options{MaxBytes: 4}, ErrTooLarge, ""},
		"images over the limit":    {"![](logo.svg)", Options{Assets: dir, MaxBytes: 100}, ErrTooLarge, ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Typst([]byte(tt.src), tt.opts)
			if !errors.Is(err, tt.want) || !strings.Contains(err.Error(), tt.text) {
				t.Errorf("got %v, want %v mentioning %q", err, tt.want, tt.text)
			}
		})
	}
}

func TestEveryLocaleLabelsEveryCallout(t *testing.T) {
	design, err := assets.ReadFile("assets/typst/" + designFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"en", "cs", "sk"} {
		l := localeFor(code)
		if l.contents == "" || l.untitled == "" || l.done == "" || l.open == "" {
			t.Errorf("%s lacks a built-in label", code)
		}
		for _, kind := range []callout{calloutNote, calloutTip, calloutImportant, calloutWarning, calloutCaution} {
			if l.callouts[kind] == "" {
				t.Errorf("%s has no label for %s", code, kind)
			}
		}
	}
	for _, kind := range []callout{calloutNote, calloutTip, calloutImportant, calloutWarning, calloutCaution} {
		if !bytes.Contains(design, []byte("\n  "+string(kind)+": ")) {
			t.Errorf("the design has no tone for %s", kind)
		}
	}
}

// The showcase's Typst markup, pinned so a change to the writer shows up in
// review. Run go test -run TestGolden -update after an intended change.
func TestGolden(t *testing.T) {
	src, err := os.ReadFile("testdata/showcase.md")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := project(t, string(src), Options{Assets: os.DirFS("testdata")})
	const golden = "testdata/showcase.typ"
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("main.typ differs from %s; rerun with -update if that is intended", golden)
	}
}

// fixedSyntax is everything the writer may emit outside string literals. If a
// document's text ever escaped its string, it would show up here.
var fixedSyntax = regexp.MustCompile(`^(?:` + strings.Join([]string{
	`#import : \*`, `#`, `#show: elegant\.with\(json\(\)\)`,
	`#(?:prose|lead|strong|emph|strike|footnote|link|quote\(block: true\)|keep|sep|raw|rule\(\)|linebreak\(\)|callout|checklist|list|enum|terms|data-table|section|codeblock|picture|label)`,
	`terms\.item`, `label`, `\(`, `\)`, `\[`, `\]`, `, `, `,`,
	`(?:tight|start|dense|width|alt|block): `, `true|false|none|left|right|center`, `\d+(?:\.\d+)?(?:pt)?`,
	"\n", ` `,
}, "|") + `)+$`)

// skeleton removes the string literals from Typst markup the writer made.
func skeleton(t testing.TB, src string) string {
	t.Helper()
	var b strings.Builder
	in := false
	for i := 0; i < len(src); i++ {
		c := src[i]
		switch {
		case in && c == '\\':
			i++ // the escaped character is part of the string
		case c == '"':
			in = !in
		case !in:
			b.WriteByte(c)
		}
	}
	if in {
		t.Fatalf("unterminated string in:\n%s", src)
	}
	return b.String()
}

func FuzzTypst(f *testing.F) {
	showcase, _ := os.ReadFile("testdata/showcase.md")
	for _, seed := range []string{
		string(showcase), "> [!NOTE]", "> [!NOTE] **a\n> b**", "#import \"@preview/x:1.0.0\"",
		"]#eval(\"1\")[", "\"\\\"#x", "$x$ <l> @r *a* _b_ = h", "[a](#x \"t\")", "|a|\n|-|\n|`]`|",
		"- [x] ]\n- [ ]#", "Term\n: ]", "a[^1]\n\n[^1]: ]#x", "```]\n#x\n```", "\x00\x01 \xff",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		p, err := Typst([]byte(src), Options{Lang: "cs"})
		if err != nil {
			return // invalid front matter and the like
		}
		rest := skeleton(t, string(p.Files[MainFile]))
		if !fixedSyntax.MatchString(rest) {
			t.Errorf("text outside a string literal:\n%q", rest)
		}
	})
}
