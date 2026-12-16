# Contributing

Issues and pull requests are welcome. For a larger change, please open an issue
first.

## Setup

Go (the version in `go.mod`) and Chrome. Then:

```sh
make help     # list the targets
make check    # what CI runs: lint, tests, WebAssembly build, vulnerabilities
```

`make samples` also needs poppler, for `pdftoppm`.

## Rules

- **A change comes with a test that fails without it.** Tests describe what a
  document turns into, not how the code does it.
- **Treat documents as hostile.** Anything that could reach the network, the
  file system or a script needs a test that it cannot.
- **Everything stays bounded:** time, size, concurrency.
- **Only `renderer.go` talks to the browser.** The rest must compile to
  WebAssembly. The linter checks this.
- **Pin versions** of tools, actions and images. Renovate updates them.
- Add a line to `CHANGELOG.md` when users will notice the change.

## Changing the look

Edit `assets/style.css`, render `testdata/showcase.md`, which contains every
element, and look at each page:

```sh
go run ./cmd/elegantpdf testdata/showcase.md -o showcase.pdf
```

Add before and after pictures to the pull request. Use fixed-weight fonts:
Chrome embeds variable ones as Type 3, which some viewers draw badly. A test
guards this.

## Adding a language

Add a case to `localeFor` in `locale.go` with its quotes and labels, a row to
`TestEveryLocaleLabelsEveryCallout`, and tests for its typographic rules.

Why things are the way they are is in [docs/decisions](docs/decisions).
