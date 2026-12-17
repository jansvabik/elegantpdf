# 1. Chrome lays out the page

Date: 2026-12-17. Status: superseded by [2. Typst lays out the page](0002-typst-lays-out-the-page.md).

## Context

Good pages need line breaking, balanced tables, kept-together blocks, page
numbers, font embedding, bookmarks and tags for screen readers. We want that
from a Go library, with a design that is easy to change.

## Decision

Go turns markdown into one self-contained HTML page. Headless Chrome prints it.

## Alternatives

- **A Go PDF library.** No browser needed, but we would write the layout engine
  ourselves, and tables and typography are the hard part.
- **Typst.** Excellent typography, one binary, runs as WebAssembly. Styling is
  in its own language, and calling it from Go means bundling another program.
  The best choice if Chrome ever becomes a problem.
- **LaTeX.** Great output, a very large installation, hard to restyle.
- **JavaScript in the user's browser.** Web pages cannot call the print engine;
  they can only open the print dialog.

## Consequences

- Servers need Chrome: about 300 MB, and memory per document. The Docker image
  includes it.
- Chrome is a large attack surface, so the page gets no scripts and no network.
- The look is ordinary CSS.
- Upgrading Chrome can move line and page breaks slightly.
- The HTML step has no browser code, so it can run as WebAssembly for previews.
