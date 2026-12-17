package elegantpdf

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"
)

// newRenderer uses the real typst, which these tests need.
func newRenderer(t testing.TB, cfg Config) *Renderer {
	t.Helper()
	if testing.Short() {
		t.Skip("needs Typst")
	}
	cfg.TypstPath = os.Getenv("ELEGANTPDF_TYPST")
	r, err := New(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	return r
}

// fakeTypst writes a script that stands in for typst: it answers --version
// with version and runs compile as given. Unix only.
func fakeTypst(t *testing.T, version, compile string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script")
	}
	path := filepath.Join(t.TempDir(), "typst")
	script := "#!/bin/sh\nif [ \"$1\" = --version ]; then echo '" + version + "'; exit 0; fi\n" + compile + "\n"
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

func showcase(t testing.TB) ([]byte, Options) {
	t.Helper()
	src, err := os.ReadFile("testdata/showcase.md")
	if err != nil {
		t.Fatal(err)
	}
	return src, Options{Assets: os.DirFS("testdata")}
}

func TestRenderProducesAnAccessiblePDF(t *testing.T) {
	r := newRenderer(t, Config{})
	src, opts := showcase(t)
	pdf, err := r.Render(t.Context(), src, opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"%PDF-", "/StructTreeRoot", "/Outlines", "/Lang(en)", "/FontFile2", "pdfuaid:part", "/DisplayDocTitle true"} {
		if !bytes.Contains(pdf, []byte(want)) {
			t.Errorf("the PDF has no %s", want)
		}
	}
	// Type 3 fonts look rough in some viewers.
	if bytes.Contains(pdf, []byte("/Type3")) {
		t.Error("a font is embedded as Type 3")
	}
}

// Documents written to trip the writer up must still compile, as accessible
// PDFs: anything that escaped a string literal would break the build.
func TestRenderCompilesHostileDocuments(t *testing.T) {
	r := newRenderer(t, Config{})
	docs := map[string]string{
		"typst syntax":     "#import \"@preview/x:1.0.0\": *\n\n#eval(\"1\") $x^2$ <l> @ref = H\n\n- a #b\n+ c\n/ d: e\n\n```typ\n#panic()\n```",
		"brackets":         "]] [[ ) ( } {\n\n> ]\n\n|a]|b[|\n|-|-|\n|`]`|\\]|",
		"escapes":          "a\\ b \\\\ c \\\" d \x00 e \x07 f \xff g   h",
		"no title or text": "",
		"only a rule":      "---",
		"deep headings":    "###### Six\n\n#### Four\n\n# One\n\n### Three",
		"empty parts":      "- \n\n1. \n\n> \n\n> [!NOTE]\n\n|a|\n|-|\n||\n\nTerm\n: ",
		"footnotes":        "a[^x] b[^x] c[^missing]\n\n[^x]: One\n\n    two\n\n[^y]: unused",
		"long word":        strings.Repeat("x", 500) + "\n\n|" + strings.Repeat("a/", 200) + "|\n|-|\n|1|",
		"links":            "[a](#nowhere) [b](javascript:x) [c](<a b>) <https://x.y/\"> <a@b.c> [d](mailto:a@b.c)",
	}
	for name, src := range docs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pdf, err := r.Render(t.Context(), []byte(src), Options{Lang: "cs", TOC: true})
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
				t.Error("not a PDF")
			}
		})
	}
}

// The preview pages are the PDF's pages, laid out by the same engine.
func TestRenderSVGMatchesThePDF(t *testing.T) {
	r := newRenderer(t, Config{})
	src, opts := showcase(t)
	pages, err := r.RenderSVG(t.Context(), src, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 3 { // as many as the PDF has; see the comparison in docs
		t.Fatalf("the showcase has 3 pages, got %d", len(pages))
	}
	for i, p := range pages {
		if !bytes.Contains(p, []byte("<svg")) || !bytes.Contains(p, []byte(`viewBox="0 0 595.`)) {
			t.Errorf("page %d is not an A4 SVG", i+1)
		}
		if bytes.Contains(p, []byte("<script")) || bytes.Contains(p, []byte("<foreignObject")) {
			t.Errorf("page %d has active content", i+1)
		}
	}
	one, err := r.RenderSVG(t.Context(), []byte("x"), Options{})
	if err != nil || len(one) != 1 {
		t.Errorf("one page: got %d pages, %v", len(one), err)
	}
}

func TestRenderWaitsForAFreeSlot(t *testing.T) {
	r := newRenderer(t, Config{MaxConcurrent: 2})
	src, opts := showcase(t)
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			if _, err := r.Render(t.Context(), src, opts); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	r.slots <- struct{}{}
	r.slots <- struct{}{}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := r.Render(ctx, src, opts); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v while every slot is taken", err)
	}
}

func TestRenderStopsAtTheTimeout(t *testing.T) {
	hang := fakeTypst(t, "typst 0.15.1", "exec sleep 30")
	r, err := New(t.Context(), Config{TypstPath: hang})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.cfg.Timeout = 200 * time.Millisecond
	start := time.Now()
	if _, err := r.Render(t.Context(), []byte("x"), Options{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("own timeout: got %v", err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if _, err := r.Render(ctx, []byte("x"), Options{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("caller's deadline: got %v", err)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("a hung typst held the caller for %v", took)
	}
}

func TestRenderReportsTypstErrors(t *testing.T) {
	broken := fakeTypst(t, "typst 0.15.1", "echo 'error: something broke' >&2; exit 1")
	r, err := New(t.Context(), Config{TypstPath: broken})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	_, err = r.Render(t.Context(), []byte("x"), Options{})
	if err == nil || !strings.Contains(err.Error(), "something broke") {
		t.Errorf("got %v", err)
	}
	if errors.Is(err, ErrInvalidDocument) {
		t.Error("a failed compile is not the author's fault")
	}
}

func TestNewChecksTypst(t *testing.T) {
	tests := map[string]struct {
		path string
		want string
	}{
		"missing":     {filepath.Join(t.TempDir(), "no-typst"), "typst not found"},
		"too old":     {fakeTypst(t, "typst 0.14.2 (abc)", "exit 1"), "0.15.0 or newer"},
		"not typst":   {fakeTypst(t, "something else", "exit 1"), "0.15.0 or newer"},
		"new enough":  {fakeTypst(t, "typst 0.15.0", "exit 0"), ""},
		"much newer":  {fakeTypst(t, "typst 1.2.0 (abc)", "exit 0"), ""},
		"minor ahead": {fakeTypst(t, "typst 0.16.0", "exit 0"), ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			r, err := New(t.Context(), Config{TypstPath: tt.path})
			if tt.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				r.Close()
				return
			}
			if !errors.Is(err, ErrNoTypst) || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v, want ErrNoTypst mentioning %q", err, tt.want)
			}
		})
	}
}

func TestCloseCleansUp(t *testing.T) {
	r := newRenderer(t, Config{})
	work := r.work
	r.Close()
	r.Close() // twice is fine
	if _, err := os.Stat(work); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the working folder is still there: %v", err)
	}
	if _, err := r.Render(t.Context(), []byte("x"), Options{}); !errors.Is(err, ErrClosed) {
		t.Errorf("got %v", err)
	}
}

func TestRenderLeavesNoFilesBehind(t *testing.T) {
	r := newRenderer(t, Config{})
	src, opts := showcase(t)
	if _, err := r.Render(t.Context(), src, opts); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(r.work)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "fonts" && e.Name() != "packages" {
			t.Errorf("left behind: %s", e.Name())
		}
	}
}

// A document must not be able to make the server call other machines.
func TestRenderNeverUsesTheNetwork(t *testing.T) {
	r := newRenderer(t, Config{})
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer srv.Close()

	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9">` +
		`<style>@import url(` + srv.URL + `/c.css); rect { fill: url(` + srv.URL + `/d.svg#x) }</style>` +
		`<rect width="9" height="9"/></svg>`
	src := "![](a.svg)\n\n[link](" + srv.URL + ")\n\n<img src=\"" + srv.URL + "\">\n\n" +
		"#import \"@preview/cetz:0.3.0\"\n\n```typ\n#import \"@preview/cetz:0.3.0\"\n```\n"
	opts := Options{Assets: fstest.MapFS{"a.svg": {Data: []byte(svg)}}}
	if _, err := r.Render(t.Context(), []byte(src), opts); err != nil {
		t.Fatal(err)
	}
	if n := hits.Load(); n != 0 {
		t.Errorf("%d requests left the renderer", n)
	}
}

func TestRenderMakesUAWhenItCan(t *testing.T) {
	r := newRenderer(t, Config{})
	ua, err := r.Render(t.Context(), []byte("# Plain\n\ntext"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(ua, []byte("pdfuaid:part")) {
		t.Error("a plain document is not PDF/UA")
	}
	// No built-in font has an emoji, which PDF/UA does not allow. The page is
	// still made, tagged, without claiming the standard.
	emoji, err := r.Render(t.Context(), []byte("# Hi \U0001F44B\n\ntext"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(emoji, []byte("pdfuaid:part")) || !bytes.Contains(emoji, []byte("/StructTreeRoot")) {
		t.Error("want a tagged PDF that does not claim PDF/UA")
	}
}

// An SVG must not be able to read files next to it.
func TestRenderKeepsImagesInTheirFolder(t *testing.T) {
	r := newRenderer(t, Config{})
	secret := filepath.Join(t.TempDir(), "secret.png")
	if err := os.WriteFile(secret, []byte("\x89PNG"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, href := range []string{"file://" + secret, secret, "../meta.json", "images/1.svg", "http://127.0.0.1:9/x.png"} {
		svg := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:x="http://www.w3.org/1999/xlink" width="9" height="9"><image x:href="` + href + `" width="9" height="9"/></svg>`
		opts := Options{Assets: fstest.MapFS{"a.svg": {Data: []byte(svg)}}}
		if _, err := r.Render(t.Context(), []byte("![](a.svg)"), opts); !errors.Is(err, ErrInvalidDocument) {
			t.Errorf("an SVG referring to %s: got %v", href, err)
		}
	}
}

func TestVersionAtLeast(t *testing.T) {
	tests := []struct {
		output, want string
		ok           bool
	}{
		{"typst 0.15.1 (abc)", "0.15.0", true},
		{"typst 0.15.0", "0.15.0", true},
		{"typst 0.14.9", "0.15.0", false},
		{"typst 1.0.0", "0.15.0", true},
		{"typst 0.15.0", "0.15.1", false},
		{"Typst 0.15.0", "0.15.0", false},
		{"", "0.15.0", false},
	}
	for _, tt := range tests {
		if got := versionAtLeast(tt.output, tt.want); got != tt.ok {
			t.Errorf("versionAtLeast(%q, %q) = %v", tt.output, tt.want, got)
		}
	}
}

func BenchmarkRender(b *testing.B) {
	r := newRenderer(b, Config{})
	src, opts := showcase(b)
	for b.Loop() {
		if _, err := r.Render(b.Context(), src, opts); err != nil {
			b.Fatal(err)
		}
	}
}

// Accented capitals kern with the next letter like their plain forms, in every
// style. Fonts cut into separate Latin and Latin Extended files lose that.
func TestFontsKernAccentedLetters(t *testing.T) {
	r := newRenderer(t, Config{})
	doc := `#let w(s, ..style) = measure(text(font: "Schibsted Grotesk", ..style, s)).width
#context for style in ((weight: 400), (weight: 600), (weight: 700), (style: "italic"), (style: "italic", weight: 700)) {
  for (accented, plain) in (("Ťa", "Ta"), ("Ťo", "To"), ("Ře", "Re")) {
    // Within rounding: the lost kerning was about a tenth of an em.
    assert(calc.abs((w(accented, ..style) - w(plain, ..style)).pt()) < 0.05, message: accented + " kerns unlike " + plain + " in " + repr(style))
  }
  assert(w("Ta", ..style) < w("T", ..style) + w("a", ..style), message: "no kerning in " + repr(style))
}`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, MainFile), []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.typstCompile(t.Context(), dir, "-", "--format", "pdf"); err != nil {
		t.Fatal(err)
	}
}
