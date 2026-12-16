#!/usr/bin/env bash
# Renders the examples and the picture at the top of the README.
# Needs Chrome and poppler (pdftoppm).
set -euo pipefail
cd "$(dirname "$0")/.."

chrome=${ELEGANTPDF_CHROME:-"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"}
work=$(mktemp -d)
trap 'rm -rf "${work:?}"' EXIT

go run ./cmd/elegantpdf examples/*.md
pdftoppm -r 126 -png examples/proposal.pdf "$work/proposal"
pdftoppm -r 126 -png examples/typografie.pdf "$work/typografie"

cat > "$work/hero.html" <<'HTML'
<style>
  body { margin: 0; height: 800px; overflow: hidden; background: #dfe4ea; display: flex; gap: 40px; padding: 60px 60px 0; box-sizing: border-box; }
  img { width: 520px; height: 736px; object-fit: cover; object-position: top; flex: none; }
  img + img { margin-top: 70px; }
  img + img + img { margin-top: 140px; }
</style>
<img src="proposal-1.png"><img src="proposal-2.png"><img src="typografie-1.png">
HTML
"$chrome" --headless --hide-scrollbars --force-device-scale-factor=2 --window-size=1760,800 \
  --screenshot="$PWD/docs/images/hero.png" "file://$work/hero.html" 2>/dev/null
