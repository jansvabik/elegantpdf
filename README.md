# elegantpdf

**Markdown in, a beautifully typeset PDF out.** A command and a Go library.

![Three pages made by elegantpdf: a proposal with tables, a warning box and a checklist, and a page in Czech](docs/images/hero.png)

These pages are plain markdown: [proposal.md](examples/proposal.md)
([PDF](examples/proposal.pdf)) and [typografie.md](examples/typografie.md)
([PDF](examples/typografie.pdf)).

- **Looks finished without any styling.** One accent colour is the only choice
  you need to make.
- **Cares about the details.** Curly quotes, numbers that stay with their units,
  short tables that stay on one page, long ones that repeat their header.
- **Accessible.** PDFs follow PDF/UA where the document allows it, and are
  always tagged for screen readers, with bookmarks.
- **Fast and small.** Typesetting by [Typst](https://typst.app): a few tens of
  milliseconds per document, no browser.
- **Safe for other people's documents.** A document cannot run code, reach the
  network or read other files, and time and size are limited.

## Install

You need [Typst](https://typst.app) 0.15 or newer (`brew install typst`, or
its [releases](https://github.com/typst/typst/releases)), or the Docker image,
which includes it.

```sh
go install github.com/jansvabik/elegantpdf/cmd/elegantpdf@latest
```

Ready-made programs for macOS, Linux and Windows are on the
[releases page](https://github.com/jansvabik/elegantpdf/releases).

## Use

```sh
elegantpdf report.md                        # writes report.pdf
elegantpdf report.md -o final.pdf
elegantpdf *.md --toc --accent "#0f6b5c"
cat report.md | elegantpdf - > report.pdf
```

`elegantpdf -h` lists every flag. `-source` writes the Typst project instead of
a PDF, for anyone who wants to adjust it by hand.

With Docker, locked down so that it cannot reach anything:

```sh
docker run --rm -i --network none --read-only --tmpfs /tmp --cap-drop ALL \
  ghcr.io/jansvabik/elegantpdf:0.1 - < report.md > report.pdf
```

A document with images needs its folder: replace the last line with
`-v "$PWD:/work" -u "$(id -u):$(id -g)" ghcr.io/jansvabik/elegantpdf:0.1 report.md`.

## The document

Any markdown file works. An optional header adds more:

```yaml
---
title: A quieter reading room       # default: the first "# heading"
subtitle: One or two sentences under the title.
accent: "#0f6b5c"
lang: en                            # en, cs or sk
toc: true                           # clickable contents
footer: Text at the bottom left     # default: the title
meta:                               # any labels you like, in this order
  For: Harbour Street Library
  Date: 17 December 2026
---
```

GitHub's markdown is supported: tables, task lists, footnotes, highlighted code,
and callouts with an optional title.

```markdown
> [!WARNING] Order the chairs early
> They take eleven weeks.
```

Callouts are `NOTE`, `TIP`, `IMPORTANT`, `WARNING` and `CAUTION`.

### Languages

The language decides quotes, built-in labels, hyphenation and line-break
rules. English, Czech and Slovak are built in; others use the English rules.

The built-in fonts cover Latin scripts; Greek and Cyrillic fall back to a serif
face. System fonts are never used, so a document looks the same everywhere.

For emoji, Chinese, Arabic and other scripts, give elegantpdf a folder of fonts
that have them. They are used only for the letters the built-in fonts lack:

```sh
elegantpdf -font-path ~/fonts/noto report.md      # or ELEGANTPDF_FONT_PATH
docker run --rm -i -v ~/fonts/noto:/fonts:ro ghcr.io/jansvabik/elegantpdf:0.1 \
  -font-path /fonts - < report.md > report.pdf
```

[Noto](https://fonts.google.com/noto) covers nearly every script; Noto Color
Emoji covers emoji. Without such a font, a missing letter shows as an empty box
and the PDF is tagged but does not claim PDF/UA.

### Not supported

Raw HTML, remote images, SVGs that refer to other files, mathematics and
diagrams. Pages are A4.

## Go library

```go
r, err := elegantpdf.New(ctx, elegantpdf.Config{}) // finds typst on the PATH
if err != nil {
	return err
}
defer r.Close()

pdf, err := r.Render(ctx, markdown, elegantpdf.Options{
	Assets: os.DirFS("images"), // where images may be read from
})
```

Keep one `Renderer` for the life of the program. It is safe for concurrent use
and queues work above `Config.MaxConcurrent`. Each document is compiled by its
own `typst` process in a folder of its own.

`RenderSVG` returns the same pages as SVG images, for previews in a web page.
`Describe` reads a document's title and language without Typst, for example
to name the downloaded file. `Typst` returns the Typst project without running anything.

`errors.Is` with `ErrInvalidDocument` or `ErrTooLarge` tells a bad document from
a failure on your side. The
[package documentation](https://pkg.go.dev/github.com/jansvabik/elegantpdf) has
an example of a web service.

## Security

Documents are treated as hostile. [SECURITY.md](SECURITY.md) says what that
covers, what is up to you, and how to report a problem.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## Licence

[MIT](LICENSE). The embedded fonts, Schibsted Grotesk and JetBrains Mono, are
under the [SIL Open Font License](assets/fonts). Typst is under the
[Apache License 2.0](https://github.com/typst/typst/blob/main/LICENSE); the
Docker image includes it.
