// Package elegantpdf turns markdown into a typeset PDF.
//
// Markdown becomes a Typst project (see Typst), which the typst command
// compiles (see Renderer), so Typst 0.15 or newer must be installed. The
// design and its fonts are embedded.
//
// Documents are treated as untrusted: their text reaches Typst only as string
// literals, raw HTML is dropped, Typst gets no network, packages or system
// fonts, images are read only from Options.Assets, and size, time and
// concurrency are bounded.
package elegantpdf
