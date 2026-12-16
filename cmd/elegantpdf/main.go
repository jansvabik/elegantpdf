// Command elegantpdf converts markdown files to PDF.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/jansvabik/elegantpdf"
)

const (
	stdio = "-" // stands for standard input or output

	envChrome    = "ELEGANTPDF_CHROME"
	envNoSandbox = "ELEGANTPDF_NO_SANDBOX"

	usage = `Usage: elegantpdf [flags] file.md [more.md ...]

Writes file.pdf next to each file. Use - to read standard input.

`
)

// version is set by the release build.
var version = ""

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := command{os.Stdin, os.Stdout, os.Stderr}.run(ctx, os.Args[1:])
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "elegantpdf:", err)
		os.Exit(1)
	}
}

type command struct {
	stdin          io.Reader
	stdout, stderr io.Writer
}

type settings struct {
	inputs  []string
	output  string
	html    bool
	version bool
	options elegantpdf.Options
	browser elegantpdf.Config
}

func (c command) run(ctx context.Context, args []string) error {
	s, err := c.parse(args)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	if s.version {
		_, err := fmt.Fprintln(c.stdout, versionString())
		return err
	}

	convert, ext := htmlPage, ".html"
	if !s.html {
		r, err := elegantpdf.New(ctx, s.browser)
		if err != nil {
			return err
		}
		defer r.Close()
		convert, ext = r.Render, ".pdf"
	}
	for _, in := range s.inputs {
		out := s.output
		if out == "" {
			out = outputName(in, ext)
		}
		if err := c.convert(ctx, in, out, s.options, convert); err != nil {
			return fmt.Errorf("%s: %w", in, err)
		}
	}
	return nil
}

func (c command) parse(args []string) (settings, error) {
	var s settings
	fl := flag.NewFlagSet("elegantpdf", flag.ContinueOnError)
	fl.SetOutput(c.stderr)
	fl.StringVar(&s.output, "o", "", "output file, or - for standard output (one input only)")
	fl.StringVar(&s.options.Accent, "accent", "", "accent colour, e.g. #1f4fd8")
	fl.StringVar(&s.options.Lang, "lang", "", "document language, e.g. cs")
	fl.BoolVar(&s.options.TOC, "toc", false, "add a table of contents")
	fl.BoolVar(&s.html, "html", false, "write the HTML page instead of a PDF (needs no Chrome)")
	fl.StringVar(&s.browser.ChromePath, "chrome", os.Getenv(envChrome), "path to Chrome or Chromium (env "+envChrome+")")
	fl.BoolVar(&s.browser.NoSandbox, "no-sandbox", os.Getenv(envNoSandbox) != "", "run Chrome without its sandbox, for containers (env "+envNoSandbox+")")
	fl.DurationVar(&s.browser.Timeout, "timeout", elegantpdf.DefaultTimeout, "time limit for one document")
	fl.BoolVar(&s.version, "version", false, "print the version")
	fl.Usage = func() {
		_, _ = fmt.Fprint(c.stderr, usage)
		fl.PrintDefaults()
	}

	// The flag package stops at the first file name; keep going after it.
	for {
		if err := fl.Parse(args); err != nil {
			return s, err
		}
		if fl.NArg() == 0 {
			break
		}
		s.inputs = append(s.inputs, fl.Arg(0))
		args = fl.Args()[1:]
	}

	switch {
	case s.version:
		return s, nil
	case len(s.inputs) == 0:
		fl.Usage()
		return s, errors.New("no input file")
	case s.output != "" && len(s.inputs) > 1:
		return s, errors.New("-o works with one input file")
	}
	return s, nil
}

type converter func(context.Context, []byte, elegantpdf.Options) ([]byte, error)

func htmlPage(_ context.Context, src []byte, o elegantpdf.Options) ([]byte, error) {
	return elegantpdf.HTML(src, o)
}

func (c command) convert(ctx context.Context, in, out string, opts elegantpdf.Options, convert converter) error {
	src, dir, err := c.read(in)
	if err != nil {
		return err
	}
	// A root, unlike os.DirFS, does not follow links out of the folder.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	opts.Assets = root.FS()

	result, err := convert(ctx, src, opts)
	if err != nil {
		return err
	}
	if out == stdio {
		_, err = c.stdout.Write(result)
		return err
	}
	if in != stdio && filepath.Clean(out) == filepath.Clean(in) {
		return errors.New("the output would overwrite the input; choose another name with -o")
	}
	if err := os.WriteFile(out, result, 0o644); err != nil { //nolint:gosec // a document the user asked for, readable like any other file
		return err
	}
	_, err = fmt.Fprintln(c.stderr, out)
	return err
}

func (c command) read(name string) (src []byte, dir string, err error) {
	if name == stdio {
		src, err = io.ReadAll(io.LimitReader(c.stdin, elegantpdf.DefaultMaxBytes+1))
		return src, ".", err
	}
	src, err = os.ReadFile(name) //nolint:gosec // the user names the file
	return src, filepath.Dir(name), err
}

func outputName(in, ext string) string {
	if in == stdio {
		return stdio
	}
	return strings.TrimSuffix(in, filepath.Ext(in)) + ext
}

func versionString() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "unknown"
}
