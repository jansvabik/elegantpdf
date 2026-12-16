package elegantpdf

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/chromedp/chromedp"
)

// newRenderer starts a real Chrome, which these tests need.
func newRenderer(t testing.TB, cfg Config) *Renderer {
	t.Helper()
	if testing.Short() {
		t.Skip("needs Chrome")
	}
	cfg.ChromePath = os.Getenv("ELEGANTPDF_CHROME")
	cfg.NoSandbox = os.Getenv("ELEGANTPDF_NO_SANDBOX") != ""
	r, err := New(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	return r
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
	for _, want := range []string{"%PDF-", "/StructTreeRoot", "/Outlines", "/Lang (en)", "/FontFile2"} {
		if !bytes.Contains(pdf, []byte(want)) {
			t.Errorf("the PDF has no %s", want)
		}
	}
	// Type 3 fonts look rough in some viewers. Variable fonts cause them.
	if bytes.Contains(pdf, []byte("/Type3")) {
		t.Error("a font is embedded as Type 3")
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
	r := newRenderer(t, Config{})
	src, opts := showcase(t)
	ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
	defer cancel()
	if _, err := r.Render(ctx, src, opts); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("caller's deadline: got %v", err)
	}
	r.cfg.Timeout = time.Millisecond
	if _, err := r.Render(t.Context(), src, opts); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("own timeout: got %v", err)
	}
	r.cfg.Timeout = DefaultTimeout
	if _, err := r.Render(t.Context(), src, opts); err != nil {
		t.Errorf("the next document failed: %v", err)
	}
}

func TestRenderSurvivesACrashedBrowser(t *testing.T) {
	r := newRenderer(t, Config{})
	src, opts := showcase(t)
	dead := r.browser
	if err := chromedp.FromContext(dead).Browser.Process().Kill(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-dead.Done():
	case <-time.After(10 * time.Second):
		t.Fatal("the crash was not noticed")
	}
	if _, err := r.Render(t.Context(), src, opts); err != nil {
		t.Errorf("after the crash: %v", err)
	}
}

func TestRenderAfterClose(t *testing.T) {
	r := newRenderer(t, Config{})
	r.Close()
	if _, err := r.Render(t.Context(), []byte("x"), Options{}); !errors.Is(err, ErrClosed) {
		t.Errorf("got %v", err)
	}
}

// A document must not be able to make the server call other machines.
func TestRenderNeverUsesTheNetwork(t *testing.T) {
	r := newRenderer(t, Config{})
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer srv.Close()

	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9"><image href="` + srv.URL + `/a.png" width="9" height="9"/></svg>`
	src := "![](a.svg)\n\n[link](" + srv.URL + ")\n\n<img src=\"" + srv.URL + "\">\n\n<iframe src=\"" + srv.URL + "\"></iframe>\n"
	opts := Options{Assets: fstest.MapFS{"a.svg": {Data: []byte(svg)}}}
	if _, err := r.Render(t.Context(), []byte(src), opts); err != nil {
		t.Fatal(err)
	}
	if n := hits.Load(); n != 0 {
		t.Errorf("%d requests left the page", n)
	}

	// The policy must hold even if raw HTML ever gets through.
	html, err := HTML([]byte("x"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	html = bytes.Replace(html, []byte("<main>"), []byte(`<main><iframe src="`+srv.URL+`"></iframe><link rel="stylesheet" href="`+srv.URL+`"><script src="`+srv.URL+`"></script>`), 1)
	tab, cancel := chromedp.NewContext(r.browser)
	defer cancel()
	if _, err := printPage(tab, string(html)); err != nil {
		t.Fatal(err)
	}
	if n := hits.Load(); n != 0 {
		t.Errorf("%d requests got past the content security policy", n)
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
