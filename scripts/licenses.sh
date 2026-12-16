#!/usr/bin/env bash
# Collects the licences of everything compiled into the command, which have to
# travel with the binary. Fails when a module has none.
set -euo pipefail
cd "$(dirname "$0")/.."
out=${1:?usage: licenses.sh <folder>}
mkdir -p "$out"

for os in darwin linux windows; do
  GOOS=$os go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' ./cmd/elegantpdf
done | sort -u | while read -r module dir; do
  files=$(find "$dir" -maxdepth 1 -type f \( -iname 'LICEN[SC]E*' -o -iname 'COPYING*' -o -iname 'NOTICE*' \))
  if [ -z "$files" ]; then
    echo "no licence found for $module" >&2
    exit 1
  fi
  mkdir -p "$out/$module"
  echo "$files" | while read -r file; do install -m 644 "$file" "$out/$module/"; done
done
install -m 644 "$(go env GOROOT)/LICENSE" "$out/go-LICENSE"
