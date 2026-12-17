package elegantpdf

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	_ "image/gif"  // decoders that check images before Typst sees them
	_ "image/jpeg" //
	_ "image/png"  //
	"io"
	"io/fs"
	"path"
	"strings"

	_ "golang.org/x/image/webp" //
)

// imageReader loads a document's images within a byte budget shared with the
// markdown. Each image is checked here, so a broken one is the author's error
// and not a failed render.
type imageReader struct {
	files  fs.FS
	budget int64
}

// picture is an image ready to be written into the Typst project.
type picture struct {
	data  []byte
	ext   string // png, jpg, gif, webp or svg
	width int    // in pixels; 0 for SVG, which says its own size
}

func (r *imageReader) spend(n int64) error {
	r.budget -= n
	if r.budget < 0 {
		return ErrTooLarge
	}
	return nil
}

func (r *imageReader) load(ref string) (picture, error) {
	data, err := r.read(ref)
	if errors.Is(err, ErrTooLarge) {
		return picture{}, err
	}
	if err == nil {
		var p picture
		p, err = imageKind(ref, data)
		if err == nil {
			return p, nil
		}
	}
	return picture{}, fmt.Errorf("%w: image %q: %w", ErrInvalidDocument, ref, err)
}

// imageKind tells the format from the content, and checks that it decodes.
func imageKind(ref string, data []byte) (picture, error) {
	if strings.EqualFold(path.Ext(ref), ".svg") {
		return picture{data: data, ext: "svg"}, checkSVG(data)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return picture{}, errors.New("unsupported type or a damaged file")
	}
	switch format {
	case "jpeg":
		format = "jpg"
	case "png", "gif", "webp":
	default:
		return picture{}, fmt.Errorf("unsupported type %s", format)
	}
	return picture{data: data, ext: format, width: cfg.Width}, nil
}

// checkSVG refuses an SVG that is not well-formed XML with an <svg> root, or
// that refers to another file or a web address. Typst would refuse those too,
// but only after the document had been handed over, as a failed render.
func checkSVG(data []byte) error {
	d := xml.NewDecoder(bytes.NewReader(data))
	root := ""
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("damaged SVG: %w", err)
		}
		el, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		if root == "" {
			root = el.Name.Local
		}
		for _, a := range el.Attr {
			if a.Name.Local == "href" && !strings.HasPrefix(a.Value, "#") && !strings.HasPrefix(a.Value, "data:") {
				return fmt.Errorf("the SVG refers to %q; embed its images as data: URLs", a.Value)
			}
		}
	}
	if root != "svg" {
		return errors.New("unsupported type: not an SVG")
	}
	return nil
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
