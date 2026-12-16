# Security

Please report problems privately through
[GitHub's security advisories](https://github.com/jansvabik/elegantpdf/security/advisories/new),
not in a public issue. Fixes go into the latest release.

## What elegantpdf protects against

Documents are untrusted. A document must not be able to:

- run scripts, or put raw HTML on the page
- make any network request
- read files outside `Options.Assets` (the command: outside the document's
  folder, links included)
- use unlimited time, memory for input, or parallel browser tabs

Each of these has a test. A way around one is a vulnerability.

## What is up to you

- **Chrome itself.** Keep it up to date. With `NoSandbox`, as in the Docker
  image, a hole in Chrome is contained only by the container. Run it without
  extra privileges and, if you can, without a network; the README shows how.
- **Limiting callers.** A service needs its own sign-in and rate limits.
- **Links.** A document may link anywhere. Only `javascript:` and similar
  addresses are removed.
