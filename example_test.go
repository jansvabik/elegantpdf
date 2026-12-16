package elegantpdf_test

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/jansvabik/elegantpdf"
)

func Example() {
	convert := func(ctx context.Context) error {
		r, err := elegantpdf.New(ctx, elegantpdf.Config{})
		if err != nil {
			return err
		}
		defer r.Close()

		pdf, err := r.Render(ctx, []byte("# Hello\n\nA **beautiful** page."), elegantpdf.Options{})
		if err != nil {
			return err
		}
		return os.WriteFile("hello.pdf", pdf, 0o600)
	}
	if err := convert(context.Background()); err != nil {
		log.Fatal(err)
	}
}

// In a web service, keep one Renderer and tell bad documents from failures.
func ExampleRenderer_Render() {
	var r *elegantpdf.Renderer // created once, at start

	http.HandleFunc("POST /pdf", func(w http.ResponseWriter, req *http.Request) {
		body := http.MaxBytesReader(w, req.Body, 1<<20)
		markdown, err := io.ReadAll(body)
		if err != nil {
			http.Error(w, "could not read the document", http.StatusBadRequest)
			return
		}
		pdf, err := r.Render(req.Context(), markdown, elegantpdf.Options{})
		switch {
		case errors.Is(err, elegantpdf.ErrInvalidDocument):
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		case errors.Is(err, elegantpdf.ErrTooLarge):
			http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
		case err != nil:
			http.Error(w, "conversion failed", http.StatusInternalServerError)
		default:
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write(pdf)
		}
	})
}
