//go:build !js

package elegantpdf

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// DefaultTimeout is the limit for one document when Config.Timeout is not set.
const DefaultTimeout = 30 * time.Second

// Config says how to run the browser. The zero value finds an installed Chrome
// and uses sensible limits.
type Config struct {
	// ChromePath is the browser's executable.
	ChromePath string
	// NoSandbox turns off Chrome's own sandbox. Containers usually need it;
	// the container is then the only isolation.
	NoSandbox bool
	// Timeout limits one Render call, including the wait for a free slot,
	// and the start of the browser.
	Timeout time.Duration
	// MaxConcurrent is how many documents are printed at once. Others wait.
	// The default is the number of CPUs.
	MaxConcurrent int
}

// Renderer keeps one browser running and prints each document in its own tab.
// If the browser dies, the next Render starts a new one. It is safe for
// concurrent use.
type Renderer struct {
	cfg   Config
	slots chan struct{}

	mu      sync.Mutex
	closed  bool
	browser context.Context
	stop    func()
}

// New starts the browser. Call Close when done.
func New(ctx context.Context, cfg Config) (*Renderer, error) {
	if cfg.Timeout <= 0 {
		cfg.Timeout = DefaultTimeout
	}
	if cfg.MaxConcurrent <= 0 {
		cfg.MaxConcurrent = runtime.NumCPU()
	}
	r := &Renderer{cfg: cfg, slots: make(chan struct{}, cfg.MaxConcurrent)}
	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	if _, err := r.liveBrowser(ctx); err != nil {
		return nil, err
	}
	return r, nil
}

// Close stops the browser. Documents still being printed fail.
func (r *Renderer) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.closed {
		r.closed = true
		r.stop()
	}
}

// Render converts one markdown document to PDF.
func (r *Renderer) Render(ctx context.Context, markdown []byte, opts Options) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.Timeout)
	defer cancel()

	html, err := HTML(markdown, opts)
	if err != nil {
		return nil, err
	}

	select {
	case r.slots <- struct{}{}:
		defer func() { <-r.slots }()
	case <-ctx.Done():
		return nil, fmt.Errorf("wait for a free slot: %w", ctx.Err())
	}

	browser, err := r.liveBrowser(ctx)
	if err != nil {
		return nil, err
	}
	tab, closeTab := chromedp.NewContext(browser)
	defer closeTab()
	defer context.AfterFunc(ctx, closeTab)()

	pdf, err := printPage(tab, string(html))
	if ctx.Err() != nil {
		return nil, fmt.Errorf("print: %w", ctx.Err())
	}
	if err != nil {
		return nil, fmt.Errorf("print: %w", err)
	}
	return pdf, nil
}

// liveBrowser returns the running browser, starting one if there is none.
func (r *Renderer) liveBrowser(ctx context.Context) (context.Context, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil, ErrClosed
	}
	if r.browser != nil {
		if r.browser.Err() == nil {
			return r.browser, nil
		}
		r.stop()
	}
	browser, stop, err := startBrowser(ctx, r.cfg)
	if err != nil {
		return nil, fmt.Errorf("start chrome: %w", err)
	}
	r.browser, r.stop = browser, stop
	return browser, nil
}

func startBrowser(ctx context.Context, cfg Config) (context.Context, func(), error) {
	opts := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	if cfg.ChromePath != "" {
		opts = append(opts, chromedp.ExecPath(cfg.ChromePath))
	}
	if cfg.NoSandbox {
		opts = append(opts, chromedp.NoSandbox)
	}
	// The browser outlives the call that started it; Close ends it.
	alloc, stopAlloc := chromedp.NewExecAllocator(context.WithoutCancel(ctx), opts...)
	browser, stopBrowser := chromedp.NewContext(alloc)
	stop := func() { stopBrowser(); stopAlloc() }

	started := context.AfterFunc(ctx, stop)
	err := chromedp.Do(browser)
	if !started() {
		err = ctx.Err()
	}
	if err != nil {
		stop()
		return nil, nil, err
	}
	return browser, stop, nil
}

func printPage(tab context.Context, html string) ([]byte, error) {
	if err := chromedp.Do(tab, chromedp.Navigate("about:blank")); err != nil {
		return nil, err
	}
	frames, err := chromedp.Call(tab, page.GetFrameTree, cdp.Empty{})
	if err != nil {
		return nil, err
	}
	_, err = chromedp.Call(tab, page.SetDocumentContent, page.SetDocumentContentParams{
		FrameID: frames.FrameTree.Frame.ID,
		HTML:    html,
	})
	if err != nil {
		return nil, err
	}
	// A font or image that fails to load is an error, not an ugly page.
	_, err = chromedp.Run(tab, chromedp.Evaluate[bool](`(async () => {
		document.body.offsetHeight;
		await Promise.all([...document.images].map(i => i.decode()));
		await document.fonts.ready;
		const failed = [...document.fonts].find(f => f.status === 'error');
		if (failed) throw new Error('font failed to load: ' + failed.family);
		return true;
	})()`, chromedp.EvalAwaitPromise))
	if err != nil {
		return nil, err
	}
	res, err := chromedp.Call(tab, page.PrintToPDF, page.PrintToPDFParams{
		PreferCSSPageSize:       new(true),
		PrintBackground:         new(true),
		GenerateTaggedPDF:       new(true),
		GenerateDocumentOutline: new(true),
	})
	return res.Data, err
}
