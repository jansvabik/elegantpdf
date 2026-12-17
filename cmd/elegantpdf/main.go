// Command elegantpdf converts markdown files to PDF.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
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

	envTypst = "ELEGANTPDF_TYPST"
	envFonts = "ELEGANTPDF_FONT_PATH"

	usage = `Usage: elegantpdf [flags] file.md [more.md ...]

Writes file.pdf next to each file. Use - to read standard input.
Needs Typst (https://typst.app) unless -source is given.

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
	source  bool
	version bool
	options elegantpdf.Options
	typst   elegantpdf.Config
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

	convert, ext := c.writeSource, "-typst"
	if !s.source {
		r, err := elegantpdf.New(ctx, s.typst)
		if err != nil {
			return err
		}
		defer r.Close()
		convert, ext = c.writePDF(r), ".pdf"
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
	if env := os.Getenv(envFonts); env != "" {
		s.typst.FontPaths = filepath.SplitList(env)
	}
	fl := flag.NewFlagSet("elegantpdf", flag.ContinueOnError)
	fl.SetOutput(c.stderr)
	fl.StringVar(&s.output, "o", "", "output file, or - for standard output (one input only)")
	fl.StringVar(&s.options.Accent, "accent", "", "accent colour, e.g. #1f4fd8")
	fl.StringVar(&s.options.Lang, "lang", "", "document language, e.g. cs")
	fl.BoolVar(&s.options.TOC, "toc", false, "add a table of contents")
	fl.BoolVar(&s.source, "source", false, "write the Typst project into a folder instead of a PDF (needs no Typst)")
	fl.StringVar(&s.typst.TypstPath, "typst", os.Getenv(envTypst), "path to the typst command (env "+envTypst+")")
	fl.Func("font-path", "a folder with more fonts, e.g. for emoji; repeatable (env "+envFonts+", "+string(filepath.ListSeparator)+"-separated)", func(v string) error {
		s.typst.FontPaths = append(s.typst.FontPaths, v)
		return nil
	})
	fl.DurationVar(&s.typst.Timeout, "timeout", elegantpdf.DefaultTimeout, "time limit for one document")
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

// converter turns one document into out.
type converter func(ctx context.Context, src []byte, opts elegantpdf.Options, out string) error

func (c command) writePDF(r *elegantpdf.Renderer) converter {
	return func(ctx context.Context, src []byte, opts elegantpdf.Options, out string) error {
		pdf, err := r.Render(ctx, src, opts)
		if err != nil {
			return err
		}
		if out == stdio {
			_, err = c.stdout.Write(pdf)
			return err
		}
		return os.WriteFile(out, pdf, 0o644) //nolint:gosec // a document the user asked for, readable like any other file
	}
}

// writeSource writes the Typst project and its fonts into the folder out.
func (c command) writeSource(_ context.Context, src []byte, opts elegantpdf.Options, out string) error {
	if out == stdio {
		return errors.New("-source writes a folder; choose its name with -o")
	}
	project, err := elegantpdf.Typst(src, opts)
	if err != nil {
		return err
	}
	err = os.Mkdir(out, 0o755) //nolint:gosec // a folder the user asked for
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s already exists; choose another name with -o", out)
	}
	if err != nil {
		return err
	}
	if err := project.WriteDir(out); err != nil {
		return err
	}
	return os.CopyFS(filepath.Join(out, "fonts"), elegantpdf.Fonts())
}

func (c command) convert(ctx context.Context, in, out string, opts elegantpdf.Options, convert converter) error {
	src, dir, err := c.read(in)
	if err != nil {
		return err
	}
	if in != stdio && filepath.Clean(out) == filepath.Clean(in) {
		return errors.New("the output would overwrite the input; choose another name with -o")
	}
	// A root, unlike os.DirFS, does not follow links out of the folder.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	opts.Assets = root.FS()

	if err := convert(ctx, src, opts, out); err != nil {
		return err
	}
	if out != stdio {
		_, err = fmt.Fprintln(c.stderr, out)
	}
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
