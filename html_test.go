package elegantpdf

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func render(t *testing.T, src string, opts Options) string {
	t.Helper()
	out, err := HTML([]byte(src), opts)
	if err != nil {
		t.Fatal(err)
	}
	_, body, _ := strings.Cut(string(out), "<body>")
	return body
}

func TestHTML(t *testing.T) {
	tests := []struct {
		name, src string
		opts      Options
		want      string
		not       string
	}{
		{name: "first heading becomes the title", src: "# Hello\n\ntext", want: `<h1>Hello</h1>`, not: `<main><h1`},
		{name: "front matter title wins", src: "---\ntitle: A\n---\n# B", want: `<h1>A</h1>`},
		{name: "meta keeps its order", src: "---\ntitle: T\nmeta:\n  Zeta: 1\n  Alpha: 2\n---\n", want: `<dt>Zeta</dt><dd>1</dd></div><div><dt>Alpha</dt>`},
		{name: "a leading rule is not front matter", src: "---\n\ntext", want: `<p>text</p>`},
		{name: "CRLF and BOM", src: "\ufeff---\r\ntitle: T\r\n---\r\ntext\r\n", want: `<h1>T</h1>`},
		{name: "raw HTML is dropped", src: "a\n\n<script>alert(1)</script>\n\n<img src=x>", not: `alert(1)`},
		{name: "unsafe links are dropped", src: "[x](javascript:alert(1))", not: `javascript`},
		{name: "title is escaped", src: "---\ntitle: <b>x</b>\n---\n", want: `<h1>&lt;b&gt;x&lt;/b&gt;</h1>`},
		{name: "callout with default label", src: "> [!WARNING]\n> Careful", opts: Options{Lang: "cs"}, want: `<p class="callout-title">Pozor</p>`, not: `[!`},
		{name: "callout with own title", src: "> [!NOTE] My <b> title\n> Text", want: `<p class="callout-title">My &lt;b&gt; title</p>`},
		{name: "callout keeps formatting", src: "> [!NOTE]\n> Some **bold**", want: `Some <strong>bold</strong>`},
		{name: "plain quote stays a quote", src: "> Text", want: "<blockquote>\n<p>Text</p>"},
		{name: "Czech quotes", src: `"ahoj"`, opts: Options{Lang: "cs"}, want: "„ahoj“"},
		{name: "single quotes around any word", src: "a 'like' and 'the end'", want: "a ‘like’ and ‘the end’"},
		{name: "Czech single quotes", src: "a 'takhle'", opts: Options{Lang: "cs"}, want: "a\u00a0‚takhle‘"},
		{name: "apostrophes", src: "It's the '90s, 'twas Alice's and the Smiths' idea", want: "It’s the ’90s, ’twas Alice’s and the Smiths’ idea"},
		{name: "apostrophe in the title", src: "---\ntitle: The children's corner\n---\n", want: "<h1>The children’s corner</h1>"},
		{name: "e-mail never breaks after e", src: "an e-mail and a well-set page", want: `an <span class="keep">e-mail</span> and a well-set page`},
		{name: "Czech prepositions", src: "dům v lese a u vody", opts: Options{Lang: "cs"}, want: "dům v lese a u vody"},
		{name: "English keeps single letters loose", src: "a house", want: "a house"},
		{name: "numbers stay whole", src: "1 250 000 Kč dne 18. 12. 2026", want: "1 250 000 Kč dne 18. 12. 2026"},
		{name: "code is left alone", src: "`v lese 5 %`", opts: Options{Lang: "cs"}, want: "<code>v lese 5 %</code>"},
		{name: "small table keeps its size", src: "|a|b|\n|-|-|\n|1|2|", want: "<table>"},
		{name: "wide table gets smaller type", src: "|a|b|c|d|e|f|g|\n|-|-|-|-|-|-|-|\n|1|2|3|4|5|6|7|", want: `<table class="dense-2">`},
		{name: "unknown callout stays a quote", src: "> [!DANGER]\n> Text", want: "<blockquote>\n<p>[!DANGER]"},
		{name: "decimal separator in number columns", src: "|a|\n|-:|\n|1,5|", want: `1<i class="sep">,</i>5`},
		{name: "long addresses can wrap in tables", src: "|a|\n|-|\n|example.com/a-long-path/to-something|", want: `path/<wbr>to-`},
		{name: "contents", src: "# T\n\n## One\n\n### Two", opts: Options{TOC: true}, want: `<li class="l2"><a href="#one">One</a></li><li class="l3"><a href="#two">Two</a></li>`},
		{name: "images are inlined", src: "![Logo](./img/a.svg)", opts: Options{Assets: fstest.MapFS{"img/a.svg": {Data: []byte("<svg/>")}}}, want: `<img src="data:image/svg+xml;base64,PHN2Zy8+" alt="Logo">`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.src, tt.opts)
			if !strings.Contains(got, tt.want) {
				t.Errorf("missing %q in:\n%s", tt.want, got)
			}
			if tt.not != "" && strings.Contains(got, tt.not) {
				t.Errorf("unexpected %q in:\n%s", tt.not, got)
			}
		})
	}
}

func TestHTMLRefuses(t *testing.T) {
	dir := os.DirFS("testdata")
	tests := map[string]struct {
		src  string
		opts Options
		want error
		text string
	}{
		"unknown front matter key": {"---\ntitel: x\n---\n", Options{}, ErrInvalidDocument, "titel"},
		"bad accent":               {"---\naccent: 'red;}'\n---\n", Options{}, ErrInvalidDocument, "accent"},
		"remote image":             {"![](https://example.com/a.png)", Options{Assets: dir}, ErrInvalidDocument, "only local"},
		"image without assets":     {"![](logo.svg)", Options{}, ErrInvalidDocument, "no folder"},
		"image outside the folder": {"![](../secret.png)", Options{Assets: dir}, ErrInvalidDocument, "inside"},
		"missing image":            {"![](nope.png)", Options{Assets: dir}, fs.ErrNotExist, "nope.png"},
		"not an image":             {"![](showcase.md)", Options{Assets: dir}, ErrInvalidDocument, "unsupported type"},
		"markdown over the limit":  {"12345", Options{MaxBytes: 4}, ErrTooLarge, ""},
		"images over the limit":    {"![](logo.svg)", Options{Assets: dir, MaxBytes: 100}, ErrTooLarge, ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := HTML([]byte(tt.src), tt.opts)
			if !errors.Is(err, tt.want) || !strings.Contains(err.Error(), tt.text) {
				t.Errorf("got %v, want %v mentioning %q", err, tt.want, tt.text)
			}
		})
	}
}

func TestTitleCannotLeaveTheStylesheet(t *testing.T) {
	out, err := HTML([]byte("---\ntitle: '\"; } </style><b id=x>'\n---\n"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out, []byte("<b id=x>")) || bytes.Contains(out, []byte(`content: ""`)) {
		t.Error("the title broke out of the footer's CSS string")
	}
}

func TestEveryLocaleLabelsEveryCallout(t *testing.T) {
	css, err := assets.ReadFile("assets/style.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"en", "cs", "sk"} {
		for _, kind := range []callout{calloutNote, calloutTip, calloutImportant, calloutWarning, calloutCaution} {
			if localeFor(code).callouts[kind] == "" {
				t.Errorf("%s has no label for %s", code, kind)
			}
		}
	}
	for _, kind := range []callout{calloutTip, calloutWarning, calloutCaution} {
		if !bytes.Contains(css, []byte(".callout."+string(kind))) {
			t.Errorf("no style for %s", kind)
		}
	}
}

func FuzzHTML(f *testing.F) {
	showcase, _ := os.ReadFile("testdata/showcase.md")
	f.Add(string(showcase))
	f.Add("> [!NOTE]")
	f.Add("> [!NOTE] **a\n> b**")
	f.Fuzz(func(t *testing.T, src string) {
		out, err := HTML([]byte(src), Options{Lang: "cs"})
		if err == nil && bytes.Contains(bytes.ToLower(out), []byte("<script")) {
			t.Error("script element in the output")
		}
	})
}
