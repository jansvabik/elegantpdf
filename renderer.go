package elegantpdf

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultTimeout is the limit for one document when Config.Timeout is not set.
const DefaultTimeout = 30 * time.Second

// MinTypstVersion is the oldest Typst the design is made for.
const MinTypstVersion = "0.15.0"

// Config says how to run Typst. The zero value finds typst on the PATH and
// uses sensible limits.
type Config struct {
	// TypstPath is the typst executable. Empty means typst on the PATH.
	TypstPath string
	// FontPaths are folders with more fonts, for scripts the built-in fonts
	// do not cover, such as Chinese or emoji. System fonts are never used,
	// so the same document looks the same on every machine.
	FontPaths []string
	// Timeout limits one Render call, including the wait for a free slot.
	Timeout time.Duration
	// MaxConcurrent is how many documents are compiled at once. Others wait.
	// The default is the number of CPUs.
	MaxConcurrent int
}

// Renderer compiles documents with Typst, each in its own folder that holds
// nothing but the document. It is safe for concurrent use.
type Renderer struct {
	cfg   Config
	typst string
	work  string // fonts/, packages/ and one folder per document
	slots chan struct{}

	mu     sync.RWMutex // held for reading by every Render; Close takes it
	closed bool
}

// New checks the Typst installation and prepares the fonts. Call Close when
// done.
func New(ctx context.Context, cfg Config) (*Renderer, error) {
	if cfg.Timeout <= 0 {
		cfg.Timeout = DefaultTimeout
	}
	if cfg.MaxConcurrent <= 0 {
		cfg.MaxConcurrent = runtime.NumCPU()
	}
	typst, err := findTypst(ctx, cfg)
	if err != nil {
		return nil, err
	}
	work, err := os.MkdirTemp("", "elegantpdf-")
	if err != nil {
		return nil, err
	}
	r := &Renderer{cfg: cfg, typst: typst, work: work, slots: make(chan struct{}, cfg.MaxConcurrent)}
	if err := r.prepare(); err != nil {
		_ = os.RemoveAll(work) // best effort: the error that matters is err
		return nil, err
	}
	return r, nil
}

func (r *Renderer) prepare() error {
	fonts := filepath.Join(r.work, "fonts")
	if err := os.CopyFS(fonts, Fonts()); err != nil {
		return fmt.Errorf("write fonts: %w", err)
	}
	// Empty: a document can never load a Typst package.
	return os.Mkdir(filepath.Join(r.work, "packages"), 0o700)
}

// Close waits for documents in progress, then deletes the working folder.
func (r *Renderer) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.closed {
		r.closed = true
		_ = os.RemoveAll(r.work) // temporary files; nothing to report
	}
}

// Render converts one markdown document to PDF.
func (r *Renderer) Render(ctx context.Context, markdown []byte, opts Options) ([]byte, error) {
	return inProject(ctx, r, markdown, opts, r.compile)
}

// RenderSVG converts one markdown document to one SVG image per page, laid
// out exactly like the PDF that Render makes. It suits previews in a web page.
// Text is drawn as shapes, so the images need no fonts.
func (r *Renderer) RenderSVG(ctx context.Context, markdown []byte, opts Options) ([][]byte, error) {
	return inProject(ctx, r, markdown, opts, r.compileSVG)
}

// inProject converts markdown to a Typst project in a folder of its own, runs
// compile on it within the time limit and a free slot, and removes it.
func inProject[T any](ctx context.Context, r *Renderer, markdown []byte, opts Options, compile func(context.Context, string) (T, error)) (T, error) {
	var none T
	ctx, cancel := context.WithTimeout(ctx, r.cfg.Timeout)
	defer cancel()

	project, err := Typst(markdown, opts)
	if err != nil {
		return none, err
	}

	select {
	case r.slots <- struct{}{}:
		defer func() { <-r.slots }()
	case <-ctx.Done():
		return none, fmt.Errorf("wait for a free slot: %w", ctx.Err())
	}

	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed {
		return none, ErrClosed
	}
	dir, err := os.MkdirTemp(r.work, "doc-")
	if err != nil {
		return none, err
	}
	defer func() { _ = os.RemoveAll(dir) }() // temporary files; nothing to report
	if err := project.WriteDir(dir); err != nil {
		return none, fmt.Errorf("write project: %w", err)
	}
	return compile(ctx, dir)
}

// compileSVG writes the pages into dir/pages and reads them back in order.
func (r *Renderer) compileSVG(ctx context.Context, dir string) ([][]byte, error) {
	pagesDir := filepath.Join(dir, "pages")
	if err := os.Mkdir(pagesDir, 0o700); err != nil {
		return nil, err
	}
	if _, err := r.typstCompile(ctx, dir, filepath.Join(pagesDir, "{p}.svg"), "--format", "svg"); err != nil {
		return nil, err
	}
	var pages [][]byte
	for n := 1; ; n++ {
		page, err := os.ReadFile(filepath.Join(pagesDir, strconv.Itoa(n)+".svg")) //nolint:gosec // our own temporary folder
		if errors.Is(err, fs.ErrNotExist) && n > 1 {
			return pages, nil
		}
		if err != nil {
			return nil, err
		}
		pages = append(pages, page)
	}
}

// compile makes an accessible PDF (PDF/UA-1) when the document allows it.
// Typst refuses that standard when, for example, a character has no glyph in
// any font, such as an emoji; the document is then compiled again as an
// ordinary PDF, which is still tagged for screen readers.
func (r *Renderer) compile(ctx context.Context, dir string) ([]byte, error) {
	pdf, err := r.typstCompile(ctx, dir, "-", "--format", "pdf", "--pdf-standard", "ua-1")
	if err != nil && ctx.Err() == nil && strings.Contains(err.Error(), "PDF/UA-1 error") {
		return r.typstCompile(ctx, dir, "-", "--format", "pdf")
	}
	return pdf, err
}

// typstCompile compiles dir's MainFile to output, - being standard output,
// which it returns.
func (r *Renderer) typstCompile(ctx context.Context, dir, output string, extra ...string) ([]byte, error) {
	fonts := append([]string{filepath.Join(r.work, "fonts")}, r.cfg.FontPaths...)
	packages := filepath.Join(r.work, "packages")
	args := []string{
		"compile",
		"--root", dir,
		"--font-path", strings.Join(fonts, string(filepath.ListSeparator)),
		"--ignore-system-fonts",
		"--package-path", packages,
		"--package-cache-path", packages,
	}
	args = append(append(args, extra...), filepath.Join(dir, MainFile), output)
	cmd := exec.CommandContext(ctx, r.typst, args...) //nolint:gosec // the executable is configuration, the arguments are ours
	cmd.Dir = dir
	cmd.Env = typstEnv(dir)
	cmd.WaitDelay = time.Second
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &limitedBuffer{max: 8 << 10, buf: &stderr}

	err := cmd.Run()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("typst: %w", ctx.Err())
	}
	if err != nil {
		return nil, fmt.Errorf("typst: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return out.Bytes(), nil
}

// typstEnv is the environment of the typst process: nothing from ours, so no
// proxy, package or font settings leak in, and caches stay in dir.
func typstEnv(dir string) []string {
	env := []string{"HOME=" + dir, "XDG_CACHE_HOME=" + dir, "XDG_DATA_HOME=" + dir}
	if root := os.Getenv("SYSTEMROOT"); root != "" {
		env = append(env, "SYSTEMROOT="+root) // Windows programs need it
	}
	return env
}

// limitedBuffer keeps the first max bytes written to it.
type limitedBuffer struct {
	max int
	buf *bytes.Buffer
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := b.max - b.buf.Len(); room > 0 {
		b.buf.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}

var typstVersion = regexp.MustCompile(`^typst (\d+)\.(\d+)\.(\d+)`)

func findTypst(ctx context.Context, cfg Config) (string, error) {
	path := cfg.TypstPath
	if path == "" {
		var err error
		if path, err = exec.LookPath("typst"); err != nil {
			return "", fmt.Errorf("%w: install Typst %s or newer from https://typst.app, or set the path", ErrNoTypst, MinTypstVersion)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "--version").Output() //nolint:gosec // the executable is configuration
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, exec.ErrNotFound) {
		return "", fmt.Errorf("%w: %s", ErrNoTypst, path)
	}
	if err != nil {
		return "", fmt.Errorf("run %s --version: %w", path, err)
	}
	if !versionAtLeast(string(out), MinTypstVersion) {
		return "", fmt.Errorf("%w: %s is %s; elegantpdf needs %s or newer", ErrNoTypst, path, strings.TrimSpace(string(out)), MinTypstVersion)
	}
	return path, nil
}

// versionAtLeast compares the output of typst --version with a version.
func versionAtLeast(output, want string) bool {
	got := typstVersion.FindStringSubmatch(output)
	need := typstVersion.FindStringSubmatch("typst " + want)
	if got == nil || need == nil {
		return false
	}
	for i := 1; i <= 3; i++ {
		g, _ := strconv.Atoi(got[i])
		n, _ := strconv.Atoi(need[i])
		if g != n {
			return g > n
		}
	}
	return true
}
