package elegantpdf

import (
	"errors"
	"strings"
	"testing"
)

func TestDescribe(t *testing.T) {
	tests := []struct {
		name, src string
		opts      Options
		want      Info
	}{
		{name: "front matter", src: "---\ntitle: Plan\nlang: cs\n---\n# Heading\n", want: Info{Title: "Plan", Lang: "cs"}},
		{name: "leading heading", src: "# Report\n\nText", want: Info{Title: "Report", Lang: "en"}},
		{name: "first heading", src: "Text\n\n## Later\n", want: Info{Title: "Later", Lang: "en"}},
		{name: "untitled", src: "Just text", want: Info{Title: "Document", Lang: "en"}},
		{name: "untitled in Czech", src: "Text", opts: Options{Lang: "cs"}, want: Info{Title: "Dokument", Lang: "cs"}},
		{name: "options win", src: "---\nlang: cs\n---\nText", opts: Options{Lang: "en"}, want: Info{Title: "Document", Lang: "en"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Describe([]byte(tt.src), tt.opts)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("Describe() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// The title a document reports is the one its PDF carries.
func TestDescribeMatchesTheProject(t *testing.T) {
	for _, src := range []string{"# A\n\ntext", "---\ntitle: B\n---\n# C", "x\n\n### D", "plain"} {
		info, err := Describe([]byte(src), Options{})
		if err != nil {
			t.Fatal(err)
		}
		if _, m := project(t, src, Options{}); m.DocumentTitle != info.Title {
			t.Errorf("%q: Describe says %q, the PDF says %q", src, info.Title, m.DocumentTitle)
		}
	}
}

func TestDescribeRefuses(t *testing.T) {
	if _, err := Describe([]byte(strings.Repeat("a", 11)), Options{MaxBytes: 10}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("over the limit: err = %v, want ErrTooLarge", err)
	}
	if _, err := Describe([]byte("---\nnope: 1\n---\n"), Options{}); !errors.Is(err, ErrInvalidDocument) {
		t.Errorf("bad front matter: err = %v, want ErrInvalidDocument", err)
	}
}
