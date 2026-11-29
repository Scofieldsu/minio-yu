#!/usr/bin/env bash
# MinIO Yu 交叉编译与打包脚本
# 用法: ./scripts/build-release.sh [版本号]
# 示例: ./scripts/build-release.sh v1.0.0

set -euo pipefail

VERSION="${1:-dev-$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")}"
BUILD_TIME="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DIST="$REPO_ROOT/dist/$VERSION"

LDFLAGS="-s -w -X main.version=$VERSION -X main.buildTime=$BUILD_TIME"

echo "Building MinIO Yu $VERSION"
echo "Repo: $REPO_ROOT"
echo "Dist: $DIST"

mkdir -p "$DIST"

# ============ Part 1: MinIO server (from fork) ============
echo ""
echo "==> Building MinIO server..."
cd "$REPO_ROOT"

PLATFORMS=(
  "windows/amd64"
  "linux/amd64"
  "darwin/amd64"
  "darwin/arm64"
)

for platform in "${PLATFORMS[@]}"; do
  GOOS="${platform%/*}"
  GOARCH="${platform#*/}"
  EXT=""
  [[ "$GOOS" == "windows" ]] && EXT=".exe"

  OUT="$DIST/minio-$GOOS-$GOARCH$EXT"
  echo "  $GOOS/$GOARCH -> $OUT"

  CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" \
    go build -trimpath -ldflags "$LDFLAGS" -o "$OUT" .
done

# ============ Part 2: Launcher ============
echo ""
echo "==> Building launcher..."
cd "$REPO_ROOT/launcher"

# Windows: systray 是纯 Go 实现，无需 CGO
OUT="$DIST/minio-yu-launcher-windows-amd64.exe"
echo "  windows/amd64 -> $OUT"
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go build -trimpath -ldflags "$LDFLAGS" -o "$OUT" .

# macOS: 需要原生编译（systray 依赖 Cocoa.framework，需要 CGO）
if [[ "$(uname)" == "Darwin" ]]; then
  for GOARCH in amd64 arm64; do
    OUT="$DIST/minio-yu-launcher-darwin-$GOARCH"
    echo "  darwin/$GOARCH -> $OUT"
    CGO_ENABLED=1 GOOS=darwin GOARCH="$GOARCH" \
      go build -trimpath -ldflags "$LDFLAGS" -o "$OUT" .
  done
else
  echo "  [skip] darwin/*: not running on macOS (systray needs Cocoa)"
fi

# Linux: systray 依赖 libappindicator (GTK)，需要原生编译或跳过
if [[ "$(uname)" == "Linux" ]] && pkg-config --exists ayatana-appindicator3-0.1 2>/dev/null; then
  OUT="$DIST/minio-yu-launcher-linux-amd64"
  echo "  linux/amd64 -> $OUT"
  CGO_ENABLED=1 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags "$LDFLAGS" -o "$OUT" .
else
  echo "  [skip] linux/amd64: systray needs libayatana-appindicator3-dev"
fi

# ============ Part 3: Package distributions ============
echo ""
echo "==> Creating distribution packages..."

# make_zip <目录名>：在 $DIST 下把目录打成 zip。优先 zip，其次 PowerShell。
make_zip() {
  local name=$1
  if command -v zip &>/dev/null; then
    (cd "$DIST" && zip -qr "$name.zip" "$name")
  elif command -v powershell.exe &>/dev/null; then
    local src dst
    src="$(cygpath -w "$DIST/$name")"
    dst="$(cygpath -w "$DIST/$name.zip")"
    powershell.exe -NoProfile -Command \
      "Compress-Archive -Force -Path '$src' -DestinationPath '$dst'"
  else
    echo "  [warn] 没有 zip 或 powershell，跳过 $name.zip"
    return 1
  fi
}

# package <goos> <goarch>：组装发布目录并打包
package() {
  local goos=$1 arch=$2 ext=""
  [[ "$goos" == "windows" ]] && ext=".exe"
  local launcher="$DIST/minio-yu-launcher-$goos-$arch$ext"
  [[ -f "$launcher" ]] || return 0
  local name="minio-yu-$VERSION-$goos-$arch"
  local pkg="$DIST/$name"
  rm -rf "$pkg" && mkdir -p "$pkg"
  cp "$DIST/minio-$goos-$arch$ext" "$pkg/minio$ext"
  cp "$launcher" "$pkg/minio-yu$ext"
  chmod +x "$pkg/minio$ext" "$pkg/minio-yu$ext"
  cat > "$pkg/README.txt" <<README
MinIO Yu $VERSION ($goos/$arch)

运行方式:
  minio-yu$ext                   前台运行（Windows 带托盘图标）
  minio-yu$ext run               命令行模式
  minio-yu$ext service install   安装为系统服务

首次运行会生成 config.env，日志在 logs/minio.log。
README
  if [[ "$goos" == "windows" ]]; then
    make_zip "$name" && echo "  -> $name.zip"
  else
    (cd "$DIST" && tar czf "$name.tar.gz" "$name") && echo "  -> $name.tar.gz"
  fi
}

package windows amd64
package darwin amd64
package darwin arm64
package linux amd64

# 校验和
(cd "$DIST" && sha256sum ./*.zip ./*.tar.gz 2>/dev/null > SHA256SUMS.txt || true)

echo ""
echo "Done. Packages in: $DIST"
ls -lh "$DIST"/*.zip "$DIST"/*.tar.gz 2>/dev/null || echo "(no packages created)"
