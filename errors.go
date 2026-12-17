package elegantpdf

import "errors"

var (
	// ErrInvalidDocument means the document itself cannot be converted: bad
	// front matter, an image that is missing or not allowed. Retrying does
	// not help; show the message to the author.
	ErrInvalidDocument = errors.New("invalid document")
	// ErrTooLarge means the document is over Options.MaxBytes.
	ErrTooLarge = errors.New("document too large")
	// ErrClosed means the Renderer was used after Close.
	ErrClosed = errors.New("renderer is closed")
	// ErrNoTypst means the typst command is missing or too old.
	ErrNoTypst = errors.New("typst not found")
)
