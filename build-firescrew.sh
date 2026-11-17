#!/usr/bin/env bash
set -e

VERSION="${1:-$(git describe --tags --always --dirty 2>/dev/null || echo "v1.0.0-$(date +%Y%m%d)")}"
mkdir -p dist

echo "Building Linux (amd64) [$VERSION]..."
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w -X 'main.Version=$VERSION'" -o dist/firescrew-linux-amd64 .

echo "Building Linux (arm64) [$VERSION]..."
CGO_ENABLED=1 GOOS=linux GOARCH=arm64 CC=aarch64-linux-gnu-gcc \
  go build -trimpath -ldflags="-s -w -X 'main.Version=$VERSION'" -o dist/firescrew-linux-arm64 .

echo "Building Windows (amd64) [$VERSION]..."
CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc \
  go build -trimpath -ldflags="-s -w -X 'main.Version=$VERSION'" -o dist/firescrew-windows-amd64.exe .

echo "All builds completed in ./dist:"
ls -lh dist/
