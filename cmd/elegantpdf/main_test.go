package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The HTML output needs no browser, so it covers everything but printing,
// which the library's own tests cover.
func TestCommand(t *testing.T) {
	dir := t.TempDir()
	doc, other := filepath.Join(dir, "doc.md"), filepath.Join(dir, "other.md")
	page := filepath.Join(dir, "page.html")
	for _, f := range []string{doc, other, page} {
		if err := os.WriteFile(f, []byte("# Title\n\ntext"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	tests := []struct {
		name   string
		args   []string
		stdin  string
		stdout string
		file   string
		err    string
	}{
		{name: "writes next to the input", args: []string{"-html", doc}, file: filepath.Join(dir, "doc.html")},
		{name: "several files", args: []string{"-html", doc, other}, file: filepath.Join(dir, "other.html")},
		{name: "flags after the file", args: []string{doc, "-html", "-o", filepath.Join(dir, "x.html")}, file: filepath.Join(dir, "x.html")},
		{name: "standard input to output", args: []string{"-html", "-"}, stdin: "# Piped", stdout: "<h1>Piped</h1>"},
		{name: "flags reach the document", args: []string{"-html", "-lang", "cs", "-"}, stdin: "x", stdout: `<html lang="cs">`},
		{name: "version", args: []string{"-version"}, stdout: "\n"},
		{name: "help is not an error", args: []string{"-h"}},
		{name: "no input", err: "no input file"},
		{name: "one output for two inputs", args: []string{"-o", "x", doc, other}, err: "one input file"},
		{name: "never overwrites the input", args: []string{"-html", page}, err: "overwrite"},
		{name: "missing file", args: []string{"-html", filepath.Join(dir, "none.md")}, err: "none.md"},
		{name: "unknown flag", args: []string{"-nope"}, err: "nope"},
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

func TestLinksOutOfTheFolderAreRefused(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "secret.svg")
	dir := t.TempDir()
	doc := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(outside, []byte("<svg/>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(doc, []byte("![](link.svg)"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "link.svg")); err != nil {
		t.Skip("no symlinks here:", err)
	}
	err := command{strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{}}.run(t.Context(), []string{"-html", doc})
	if err == nil {
		t.Error("read a file outside the document's folder")
	}
}
