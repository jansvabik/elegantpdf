# Contributing

Issues and pull requests are welcome. For a larger change, please open an issue
first.

## Setup

Go (the version in `go.mod`) and Typst (`scripts/install-typst.sh` installs
the version CI uses on Linux; `brew install typst` on a Mac). Then:

```sh
make help     # list the targets
make check    # what CI runs, apart from fuzzing: lint, tests, vulnerabilities
```

`make samples` also needs poppler, for `pdftoppm`; `make fonts` needs
`pip install fonttools`.

## Rules

- **A change comes with a test that fails without it.** Tests describe what a
  document turns into, not how the code does it.
- **Treat documents as hostile.** Anything that could reach the network, the
  file system or a script needs a test that it cannot.
- **Everything stays bounded:** time, size, concurrency.
- **Document text reaches Typst only as string literals** (`typstString`).
  `FuzzTypst` checks that nothing else gets through.
- **Only `renderer.go` runs programs.** The linter checks this.
- **Pin versions** of tools, actions and images. Renovate updates them.
- Add a line to `CHANGELOG.md` when users will notice the change.

## Changing the look

Edit `assets/typst/elegantpdf.typ`, render `testdata/showcase.md`, which
contains every element, and look at each page:

```sh
go run ./cmd/elegantpdf testdata/showcase.md -o showcase.pdf
```

Add before and after pictures to the pull request. If the writer's output
changes, `go test -run TestGolden -update` refreshes `testdata/showcase.typ`;
review its diff.

`make fonts` builds the fonts in `assets/fonts/ttf` from the Google Fonts
originals, pinned in `scripts/fonts.py`: one static font per weight, cut to
Latin and Latin Extended with all their kerning. Tests guard against Type 3
fonts, which some viewers draw badly, and against lost kerning between
accented capitals and the next letter.

## Upgrading Typst

Change the version and both checksums in `scripts/install-typst.sh` (the
release page lists them), render the showcase, and compare it with the old
one. Raise `MinTypstVersion` if the design needs the new version.

## Adding a language

Add a case to `localeFor` in `locale.go` with its quotes and labels, a row to
`TestEveryLocaleLabelsEveryCallout`, and tests for its typographic rules.

Why things are the way they are is in [docs/decisions](docs/decisions).
