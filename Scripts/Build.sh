#!/usr/bin/env bash
set -euo pipefail

# Clean up any stray Windows metadata files
find . -name "*:Zone.Identifier" -type f -delete

mkdir -p dist

trap 'rm -f /tmp/zig-macos-amd64 /tmp/zig-macos-arm64 dist/firescrew.darwin.amd64 dist/firescrew.darwin.arm64' EXIT

# 1. Windows amd64
CGO_ENABLED=1 GOOS=windows GOARCH=amd64 \
  CC="zig cc -target x86_64-windows-gnu" \
  CXX="zig c++ -target x86_64-windows-gnu" \
  go build -ldflags="-s -w" -o dist/firescrew.windows.amd64.exe .

# 2. Windows arm64 (Snapdragon / Windows on ARM)
CGO_ENABLED=1 GOOS=windows GOARCH=arm64 \
  CC="zig cc -target aarch64-windows-gnu" \
  CXX="zig c++ -target aarch64-windows-gnu" \
  go build -ldflags="-s -w" -o dist/firescrew.windows.arm64.exe .

# 3. Linux amd64 (pinned to glibc 2.31 for broad distro compatibility)
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 \
  CC="zig cc -target x86_64-linux-gnu.2.31" \
  CXX="zig c++ -target x86_64-linux-gnu.2.31" \
  go build -ldflags="-s -w" -o dist/firescrew.linux.amd64 .

# 4. Linux arm64 (pinned to glibc 2.31 for broad distro compatibility)
CGO_ENABLED=1 GOOS=linux GOARCH=arm64 \
  CC="zig cc -target aarch64-linux-gnu.2.31" \
  CXX="zig c++ -target aarch64-linux-gnu.2.31" \
  go build -ldflags="-s -w" -o dist/firescrew.linux.arm64 .

MACOS_SDK="$HOME/.local/share/macosx-sdk"

cat <<EOF > /tmp/zig-macos-amd64
#!/usr/bin/env bash
exec zig cc -target x86_64-macos --sysroot="$MACOS_SDK" -L/usr/lib -F"$MACOS_SDK/System/Library/Frameworks" "\$@"
EOF

cat <<EOF > /tmp/zig-macos-arm64
#!/usr/bin/env bash
exec zig cc -target aarch64-macos --sysroot="$MACOS_SDK" -L/usr/lib -F"$MACOS_SDK/System/Library/Frameworks" "\$@"
EOF

chmod +x /tmp/zig-macos-amd64 /tmp/zig-macos-arm64

# 5. macOS Universal (Intel amd64 + Apple Silicon arm64)
CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 \
  CC="/tmp/zig-macos-amd64" \
  go build -ldflags="-s -w" -o dist/firescrew.darwin.amd64 .

CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 \
  CC="/tmp/zig-macos-arm64" \
  go build -ldflags="-s -w" -o dist/firescrew.darwin.arm64 .

llvm-lipo -create \
  dist/firescrew.darwin.amd64 \
  dist/firescrew.darwin.arm64 \
  -output dist/firescrew.darwin.universal

rm -f dist/firescrew.darwin.amd64 dist/firescrew.darwin.arm64 /tmp/zig-macos-amd64 /tmp/zig-macos-arm64
