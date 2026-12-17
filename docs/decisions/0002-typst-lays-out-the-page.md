# 2. Typst lays out the page

Date: 2026-12-17. Status: accepted. Supersedes
[1. Chrome lays out the page](0001-chrome-lays-out-the-page.md).

## Context

Decision 1 printed an HTML page with headless Chrome. It works and looks good,
but Chrome is the heaviest part of the product by far: a 636 MB Docker image,
a browser process per server, about 150 ms per document when warm, a sandbox
that containers and CI runners have to work around, and a large attack
surface. elegantpdf is also going to run as an AWS Lambda behind a website,
where a browser is a poor fit.

Decision 1 named Typst as the choice if Chrome ever became a problem.

## Decision

Go turns markdown into a Typst project; the `typst` command compiles it.

- `Typst()` writes `main.typ`, which imports the design
  (`assets/typst/elegantpdf.typ`), reads the front matter from `meta.json` and
  calls one design function per part of the document. Every piece of the
  document's text reaches Typst as an escaped string literal, never as markup,
  so a document cannot run Typst code. A fuzz test strips the literals from
  the output and checks that nothing but the writer's fixed vocabulary is
  left.
- The design lays lines out like CSS line boxes (line height split above and
  below the text, no leading), so the old stylesheet's sizes and margins carry
  over one to one. Pages look as they did, compared side by side page by page.
- `Renderer` runs `typst compile` once per document, in a folder of its own
  that holds only that document. Typst may read nothing outside it, uses only
  the embedded fonts (`--ignore-system-fonts`), and has empty package folders,
  so it can neither fetch nor load a package. The environment is emptied, and
  time and concurrency are limited as before.
- PDFs are PDF/UA-1 when the document allows it, which Typst checks while
  compiling. When it does not, for example because an emoji has no glyph in any
  font, the document is compiled again without the standard, still tagged.
- `RenderSVG` makes one SVG per page with the same layout, for previews.
- Fonts: Typst cannot read WOFF2, and the web fonts were cut into Latin and
  Latin Extended files, which loses the kerning between them (Ť and a, Ř and
  e; Chrome lost it too). `scripts/fonts.py` builds each weight from the
  variable originals in Google Fonts, pinned by commit and checksum, and cuts
  it to both ranges at once, keeping all kerning. The output is reproducible,
  and a test checks the kerning.
- Task checkboxes are small images whose text alternative is the task's
  state ("Done", "Splněno"), so a screen reader says it. The fonts have no
  ballot-box characters to use instead.

### Running on Lambda

The Lambda bundles Typst's official static Linux build next to the Go
handler: `scripts/install-typst.sh <folder> arm64` downloads and checks the
pinned version, the one place it is pinned. The handler passes its path as
`Config.TypstPath` (for example `$LAMBDA_TASK_ROOT/typst`; the command reads
`ELEGANTPDF_TYPST`) and creates one `Renderer` per cold start, which writes the
fonts to `/tmp`.

Typst starts per document. On an Apple M-series machine, a cold
`typst compile` of the three-page test document takes about 30 ms and peaks at
about 43 MB; the two-page example takes 15 ms and 28 MB. Lambda's arm64 cores
are slower, but this stays well below the request's other costs, so there is no
need for a resident Typst process. If that ever changes, the options are, in
order: more memory (Lambda scales CPU with it), then embedding Typst (below).

## Alternatives

- **Keep Chrome.** See the context.
- **A Go PDF library** (fpdf, gopdf). We would write the typesetter: line
  breaking, hyphenation, tables across pages, a contents page with page
  numbers, tagging. Not worth it while Typst exists.
- **LaTeX.** Large, slow to start, hard to restyle.
- **Typst embedded in the Go binary** as WebAssembly, run by wazero. It would
  remove the second binary. Typst compiles to WebAssembly (typst.ts does it),
  and Rust is available here, but a wasm32-wasip1 build, its size and wazero's
  speed are unmeasured. Not needed for Lambda, which bundles the binary; worth
  a look if a single binary becomes important.
- **Typst in the visitor's browser.** Ruled out for the website: the compiler
  and fonts are tens of megabytes for a PDF of a few kilobytes. The website
  asks the Lambda for both the preview (SVG) and the PDF.

## Consequences

- The Docker image is 56 MB (distroless, two static binaries) instead of
  636 MB, and runs as a non-root user without a sandbox exception.
- A document takes about 35 ms instead of about 150 ms (the showcase, warm,
  on the same machine).
- Typst must be installed to make PDFs: Typst 0.15 or newer. `New` checks.
- `HTML()` and the WebAssembly entry point are gone; `Typst()` returns the
  project instead, and the command's `-html` became `-source`. `-chrome` and
  `-no-sandbox` became `-typst`. Breaking, before 1.0.
- Footnotes go to the foot of their page instead of the end of the document.
  The contents show page numbers. Ragged lines are hyphenated where that
  clearly evens them out.
- Scripts without a glyph in the embedded fonts (emoji, Chinese) need extra
  fonts (`Config.FontPaths`, `-font-path`). Typst's built-in fonts cover
  Greek and Cyrillic, in a serif face. The Docker image adds none: Noto Color
  Emoji alone is about 10 MB, a fifth of the image, and the Chinese, Japanese
  and Korean fonts are tens of megabytes each. Mounting a folder of fonts is
  one flag, and keeps the image small for the many documents that need none.
- The design is Typst code. It is less familiar than CSS, but each look (a
  heading level, a table density, a callout tone) is one entry in a table,
  which leaves room for themes.
