#!/usr/bin/env bash
# Renders the examples and the picture at the top of the README.
# Needs Typst and poppler (pdftoppm).
set -euo pipefail
cd "$(dirname "$0")/.."

work=$(mktemp -d)
trap 'rm -rf "${work:?}"' EXIT

go run ./cmd/elegantpdf examples/*.md
pdftoppm -r 126 -png examples/proposal.pdf "$work/proposal"
pdftoppm -r 126 -png examples/typografie.pdf "$work/typografie"

# Three pages, staggered, on a grey ground; the bottom is cut off.
cat > "$work/hero.typ" <<'TYP'
#set page(width: 1760pt, height: 800pt, margin: 0pt, fill: rgb("#dfe4ea"))
#for (i, name) in ("proposal-1.png", "proposal-2.png", "typografie-1.png").enumerate() {
  place(dx: 60pt + i * 560pt, dy: 60pt + i * 70pt, image(name, width: 520pt))
}
TYP
typst compile --root "$work" --ppi 144 "$work/hero.typ" docs/images/hero.png
