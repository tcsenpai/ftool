#!/usr/bin/env bash
# Cross-compile ftool to dist/ for the common agent hosts.
set -euo pipefail
cd "$(dirname "$0")"

OUT="dist"
mkdir -p "$OUT"

targets=(
  "darwin arm64"
  "darwin amd64"
  "linux arm64"
  "linux amd64"
)

for t in "${targets[@]}"; do
  read -r os arch <<<"$t"
  bin="$OUT/ftool-${os}-${arch}"
  echo "building $bin"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags="-s -w" -o "$bin" .
done

# Also drop a host-native copy named plainly for quick local install.
go build -trimpath -ldflags="-s -w" -o "$OUT/ftool" .
echo "done -> $OUT"
ls -lh "$OUT"
