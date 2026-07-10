#!/usr/bin/env bash
set -euo pipefail

VERSION="${1:-dev}"
mkdir -p dist

build() {
  local os="$1" arch="$2"
  local name="nightbot-scrape-${os}-${arch}"
  echo "building ${name}..."
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
    go build -trimpath -ldflags "-s -w" -o "dist/${name}" .
}

build linux amd64
build linux arm64
build darwin arm64

echo "done -> dist/"
