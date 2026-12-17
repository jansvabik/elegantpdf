package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// -source needs no Typst, so it covers everything but compiling, which
// TestPDF and the library's own tests cover.
func TestCommand(t *testing.T) {
	dir := t.TempDir()
	doc, other := filepath.Join(dir, "doc.md"), filepath.Join(dir, "other.md")
	write(t, doc, "# Title\n\ntext")
	write(t, other, "# Other")
	third := filepath.Join(dir, "third.md")
	write(t, third, "# Third")
	tests := []struct {
		name   string
		args   []string
		stdin  string
		stdout string
		file   string
		err    string
	}{
		{name: "writes next to the input", args: []string{"-source", doc}, file: filepath.Join(dir, "doc-typst", "main.typ")},
		{name: "several files", args: []string{"-source", other, "-lang", "en", third}, file: filepath.Join(dir, "third-typst", "main.typ")},
		{name: "never overwrites a folder", args: []string{"-source", doc}, err: "already exists"},
		{name: "flags after the file", args: []string{other, "-source", "-o", filepath.Join(dir, "x")}, file: filepath.Join(dir, "x", "fonts", "schibsted-grotesk-400-normal.ttf")},
		{name: "flags reach the document", args: []string{"-source", "-lang", "cs", "-o", filepath.Join(dir, "cs"), doc}, file: filepath.Join(dir, "cs", "meta.json")},
		{name: "source needs a folder", args: []string{"-source", "-"}, stdin: "x", err: "folder"},
		{name: "version", args: []string{"-version"}, stdout: "\n"},
		{name: "help is not an error", args: []string{"-h"}},
		{name: "no input", err: "no input file"},
		{name: "one output for two inputs", args: []string{"-o", "x", doc, other}, err: "one input file"},
		{name: "never overwrites the input", args: []string{"-source", "-o", doc, doc}, err: "overwrite"},
		{name: "missing file", args: []string{"-source", filepath.Join(dir, "none.md")}, err: "none.md"},
		{name: "unknown flag", args: []string{"-nope"}, err: "nope"},
		{name: "missing typst", args: []string{"-typst", filepath.Join(dir, "no-typst"), doc}, err: "typst not found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			err := command{strings.NewReader(tt.stdin), &stdout, &stderr}.run(t.Context(), tt.args)
			if tt.err != "" {
				if err == nil || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("got %v, want an error about %q", err, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(stdout.String(), tt.stdout) {
				t.Errorf("standard output has no %q", tt.stdout)
			}
			if tt.file != "" {
				if _, err := os.Stat(tt.file); err != nil {
					t.Error(err)
				}
			}
		})
	}
}

// The folder -source writes compiles as it is, as its usage text promises.
func TestSourceCompiles(t *testing.T) {
	typst, err := exec.LookPath("typst")
	if testing.Short() || err != nil {
		t.Skip("needs Typst")
	}
	dir := t.TempDir()
	doc, out := filepath.Join(dir, "doc.md"), filepath.Join(dir, "doc-typst")
	write(t, doc, "# Title\n\nSome *text*.")
	if err := (command{strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{}}).run(t.Context(), []string{"-source", doc}); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), typst, "compile", "--ignore-system-fonts", "--font-path", "fonts", "main.typ")
	cmd.Dir = out
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
}

func TestPDF(t *testing.T) {
	if _, err := exec.LookPath("typst"); testing.Short() || err != nil {
		t.Skip("needs Typst")
	}
	dir := t.TempDir()
	doc := filepath.Join(dir, "doc.md")
	write(t, doc, "# Title\n\ntext")
	var stdout bytes.Buffer
	cmd := command{strings.NewReader("# Piped"), &stdout, &bytes.Buffer{}}
	if err := cmd.run(t.Context(), []string{doc}); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "doc.pdf")); err != nil || !bytes.HasPrefix(b, []byte("%PDF-")) {
		t.Errorf("no PDF next to the input: %v", err)
	}
	if err := cmd.run(t.Context(), []string{"-"}); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(stdout.Bytes(), []byte("%PDF-")) {
		t.Error("no PDF on standard output")
	}
}

func TestLinksOutOfTheFolderAreRefused(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "secret.svg")
	dir := t.TempDir()
	doc := filepath.Join(dir, "doc.md")
	write(t, outside, "<svg/>")
	write(t, doc, "![](link.svg)")
	if err := os.Symlink(outside, filepath.Join(dir, "link.svg")); err != nil {
		t.Skip("no symlinks here:", err)
	}
	err := command{strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{}}.run(t.Context(), []string{"-source", doc})
	if err == nil {
		t.Error("read a file outside the document's folder")
	}
}
