package elegantpdf

import "io/fs"

// DefaultMaxBytes is the size limit when Options.MaxBytes is not set.
const DefaultMaxBytes = 32 << 20

// Options control one document and win over its front matter. The zero value
// is valid.
type Options struct {
	// Accent is the colour of links and rules, as #rrggbb.
	Accent string
	// Lang is a language code such as "cs" or "en". It decides quotes,
	// non-breaking spaces and the built-in labels.
	Lang string
	// TOC adds a clickable table of contents under the title.
	TOC bool
	// Assets is where images are read from. Without it, a document with
	// images is invalid.
	Assets fs.FS
	// MaxBytes limits the markdown and all its images together.
	MaxBytes int64
}
