package elegantpdf

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// imageReader inlines a document's images as data URLs, within a byte budget
// shared with the markdown.
type imageReader struct {
	files  fs.FS
	budget int64
}

func (r *imageReader) spend(n int64) error {
	r.budget -= n
	if r.budget < 0 {
		return ErrTooLarge
	}
	return nil
}

func (r *imageReader) dataURL(ref string) (string, error) {
	data, err := r.read(ref)
	if errors.Is(err, ErrTooLarge) {
		return "", err
	}
	if err != nil {
		return "", fmt.Errorf("%w: image %q: %w", ErrInvalidDocument, ref, err)
	}
	kind := http.DetectContentType(data)
	if strings.EqualFold(path.Ext(ref), ".svg") {
		kind = "image/svg+xml"
	}
	switch kind {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/svg+xml":
		return "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(data), nil
	}
	return "", fmt.Errorf("%w: image %q: unsupported type %s", ErrInvalidDocument, ref, kind)
}

func (r *imageReader) read(ref string) ([]byte, error) {
	if strings.Contains(ref, "://") || strings.HasPrefix(ref, "data:") {
		return nil, errors.New("only local files are supported")
	}
	if r.files == nil {
		return nil, errors.New("there is no folder to read images from")
	}
	name := path.Clean(ref)
	if !fs.ValidPath(name) {
		return nil, errors.New("images must be inside the document's folder")
	}
	f, err := r.files.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }() // read-only: nothing to lose
	data, err := io.ReadAll(io.LimitReader(f, r.budget+1))
	if err != nil {
		return nil, err
	}
	return data, r.spend(int64(len(data)))
}
