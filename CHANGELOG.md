# Changelog

Versions follow [Semantic Versioning](https://semver.org). Before 1.0, a minor
version may change the API or the look; the notes say so.

## Unreleased

First public version.

- `elegantpdf` command and Go library
- Tables, callouts, checklists, footnotes, definition lists, highlighted code,
  local images
- Typography for English, Czech and Slovak
- Typesetting by Typst ([decision 2](docs/decisions/0002-typst-lays-out-the-page.md)):
  about 35 ms a document, no browser
- PDF/UA-1 where the document allows it; always tagged, with bookmarks
- `RenderSVG`: the pages as SVG, for previews; `Typst`: the Typst project;
  `elegantpdf -source` writes it to a folder
- `Describe`: a document's title and language without typesetting it
- Footnotes at the foot of their page; page numbers in the contents
- Extra fonts for other scripts with `Config.FontPaths` and `-font-path`
- Limits on time, size and concurrency; no network access
- Docker image (56 MB) with Typst included
