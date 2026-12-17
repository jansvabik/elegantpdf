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
- **Accessible.** PDFs are tagged for screen readers and have bookmarks.
- **Safe for other people's documents.** No scripts, no network, and limits on
  time and size.

## Install

You need Chrome or Chromium, or the Docker image, which includes it.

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

`elegantpdf -h` lists every flag.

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

The language decides quotes, built-in labels and line-break rules. English,
Czech and Slovak are built in; others use the English rules. The built-in fonts
cover Latin scripts. Other scripts use the system's fonts, and the Docker image
includes Noto for most of them, but not for Chinese, Japanese or Korean.

### Not supported

Raw HTML, remote images, mathematics, diagrams, and page numbers in the
contents. Pages are A4.

## Go library

```go
r, err := elegantpdf.New(ctx, elegantpdf.Config{}) // starts Chrome
if err != nil {
	return err
}
defer r.Close()

pdf, err := r.Render(ctx, markdown, elegantpdf.Options{
	Assets: os.DirFS("images"), // where images may be read from
})
```

Keep one `Renderer` for the life of the program. It is safe for concurrent use,
queues work above `Config.MaxConcurrent`, and starts a new Chrome if the old one
crashes. A short document takes a fraction of a second.

`errors.Is` with `ErrInvalidDocument` or `ErrTooLarge` tells a bad document from
a failure on your side. The
[package documentation](https://pkg.go.dev/github.com/jansvabik/elegantpdf) has
an example of a web service.

`elegantpdf.HTML` returns the page without starting a browser, for previews. It
also compiles to WebAssembly: [cmd/elegantpdf-wasm](cmd/elegantpdf-wasm) makes it
a function a web page can call.

## Security

Documents are treated as hostile. [SECURITY.md](SECURITY.md) says what that
covers, what is up to you, and how to report a problem.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## Licence

[MIT](LICENSE). The embedded fonts, Schibsted Grotesk and JetBrains Mono, are
under the [SIL Open Font License](assets/fonts).
