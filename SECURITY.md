# Security

Please report problems privately through
[GitHub's security advisories](https://github.com/jansvabik/elegantpdf/security/advisories/new),
not in a public issue. Fixes go into the latest release.

## What elegantpdf protects against

Documents are untrusted. A document must not be able to:

- run Typst code, or put raw HTML on the page
- make any network request, load a Typst package, or use the system's fonts
- read files outside `Options.Assets` (the command: outside the document's
  folder, links included); SVGs that refer to other files are refused
- use unlimited time, memory for input, or parallel Typst processes

Each of these has a test. A way around one is a vulnerability.

## What is up to you

- **Typst itself.** Keep it up to date. It reads only the document's own
  folder, but a bug in it could still use a lot of memory; limit the process
  or container, and run without a network if you can. The README shows how.
- **Limiting callers.** A service needs its own sign-in and rate limits.
- **Links.** A document may link anywhere. Only `javascript:` and similar
  addresses are removed.
