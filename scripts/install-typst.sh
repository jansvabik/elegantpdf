#!/usr/bin/env bash
# Installs the Typst that elegantpdf is tested with: the official static Linux
# build, checked against its checksum. The one place its version is pinned;
# CI and the Docker image use this script, and a Lambda bundle can too.
#
# Usage: install-typst.sh <folder> [amd64|arm64]   (default: this machine)
set -euo pipefail

version=0.15.1
declare -A sums=(
  [x86_64]=a6d077d0a95eed5a2eba715b2dae06be954f624ccbf85758a03f389ded33118c
  [aarch64]=5aa8d74a3d906e60ea12a66ac2f37f8eef1b14cbad7182a745e393a10c23dcee
)

out=${1:?usage: install-typst.sh <folder> [amd64|arm64]}
case ${2:-$(uname -m)} in
  amd64 | x86_64) arch=x86_64 ;;
  arm64 | aarch64) arch=aarch64 ;;
  *) echo "unsupported architecture ${2:-$(uname -m)}" >&2; exit 1 ;;
esac

name=typst-$arch-unknown-linux-musl
work=$(mktemp -d)
trap 'rm -rf "${work:?}"' EXIT
curl -fsSL --retry 3 -o "$work/typst.tar.xz" \
  "https://github.com/typst/typst/releases/download/v$version/$name.tar.xz"
echo "${sums[$arch]}  $work/typst.tar.xz" | sha256sum -c --quiet -
tar -xJf "$work/typst.tar.xz" -C "$work"
mkdir -p "$out"
install -m 755 "$work/$name/typst" "$out/typst"
if [ "$(uname -m)" = "$arch" ]; then # not when building for another machine
  "$out/typst" --version
fi
