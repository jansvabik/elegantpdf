//go:build js && wasm

package main

import (
	"strings"
	"syscall/js"
	"testing"
)

func call(args ...any) js.Value {
	vals := make([]js.Value, len(args))
	for i, a := range args {
		vals[i] = js.ValueOf(a)
	}
	return js.ValueOf(convert(js.Undefined(), vals))
}

func TestConvertReturnsTheTypesetPage(t *testing.T) {
	out := call("---\ntitle: Hello\n---\n\nSome *text*.", map[string]any{"accent": "#0f6b5c", "toc": true})
	if e := out.Get("error"); !e.IsUndefined() {
		t.Fatalf("unexpected error: %s", e.String())
	}
	page := out.Get("html").String()
	for _, want := range []string{"<h1>Hello</h1>", "<em>text</em>", "--accent: #0f6b5c", "font/woff2;base64"} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
}

func TestConvertReportsErrors(t *testing.T) {
	cases := map[string][]any{
		"no markdown":    {},
		"not a string":   {42},
		"bad accent":     {"x", map[string]any{"accent": "red"}},
		"image no files": {"![a](a.png)"},
		"too big":        {strings.Repeat("a", maxBytes+1)},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			if call(args...).Get("error").IsUndefined() {
				t.Fatal("want an error")
			}
		})
	}
}

func TestConvertIgnoresOptionsOfTheWrongType(t *testing.T) {
	out := call("# Title", map[string]any{"accent": 1, "toc": "yes"})
	if e := out.Get("error"); !e.IsUndefined() {
		t.Fatalf("unexpected error: %s", e.String())
	}
}
