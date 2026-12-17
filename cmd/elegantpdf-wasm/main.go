//go:build js && wasm

// Command elegantpdf-wasm runs the markdown to HTML step in a web page.
//
// It registers one global function and then waits for calls:
//
//	elegantpdfHTML(markdown, {accent, lang, toc}) -> {html} or {error}
//
// The result is the same self-contained page that the command prints to PDF,
// so a browser can show it or print it. Images are not supported, because a
// web page has no folder to read them from.
package main

import (
	"syscall/js"

	"github.com/jansvabik/elegantpdf"
)

// maxBytes keeps a pasted document from exhausting the tab's memory.
const maxBytes = 4 << 20

func main() {
	js.Global().Set("elegantpdfHTML", js.FuncOf(convert))
	select {}
}

func convert(_ js.Value, args []js.Value) any {
	if len(args) == 0 || args[0].Type() != js.TypeString {
		return result(nil, "elegantpdfHTML needs the markdown as a string")
	}
	page, err := elegantpdf.HTML([]byte(args[0].String()), options(args[1:]))
	if err != nil {
		return result(nil, err.Error())
	}
	return result(page, "")
}

func options(args []js.Value) elegantpdf.Options {
	opts := elegantpdf.Options{MaxBytes: maxBytes}
	if len(args) == 0 || args[0].Type() != js.TypeObject {
		return opts
	}
	o := args[0]
	if v := o.Get("accent"); v.Type() == js.TypeString {
		opts.Accent = v.String()
	}
	if v := o.Get("lang"); v.Type() == js.TypeString {
		opts.Lang = v.String()
	}
	if v := o.Get("toc"); v.Type() == js.TypeBoolean {
		opts.TOC = v.Bool()
	}
	return opts
}

func result(page []byte, msg string) map[string]any {
	if msg != "" {
		return map[string]any{"error": msg}
	}
	return map[string]any{"html": string(page)}
}
