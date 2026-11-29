#!/usr/bin/env bash
# MinIO Yu 构建脚本（Linux / Git Bash），与 scripts/build-release.ps1 流程、参数、产物一致：
#   前端源码哈希没变就跳过前端构建；--quick 只编本机平台到 dist/local/；
#   发布模式生成 dist/<版本>/ 下的 Windows exe、Linux tar.gz 与 SHA256SUMS.txt。
#
# 用法:
#   scripts/build-release.sh --quick                 # 本机调试版
#   scripts/build-release.sh --quick --force         # 同上，强制重建前端
#   scripts/build-release.sh --web-only              # 只构建前端
#   scripts/build-release.sh --version v1.0.0        # 发布
#   scripts/build-release.sh --skip-web --targets linux   # CI：使用已下载的前端产物，只编 Linux

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
WEB_DIR="$REPO_ROOT/web-console"
EMBED_DIR="$REPO_ROOT/pkg/yuconsoleassets/dist"
# 放在 dist 外：dist 整个被 go:embed 打进程序
STAMP_FILE="$REPO_ROOT/pkg/yuconsoleassets/.build-hash"
LINUX_README="$REPO_ROOT/scripts/release/README-linux.md"
VERSION_VAR="github.com/minio/minio/internal/yulauncher.Version"

VERSION=""
QUICK=0
FORCE=0
WEB_ONLY=0
SKIP_WEB=0
TARGETS="windows,linux"

if [ -t 1 ]; then
  C_STEP=$'\033[36m' C_OK=$'\033[32m' C_WARN=$'\033[33m' C_ERR=$'\033[31m' C_HEAD=$'\033[35m' C_END=$'\033[0m'
else
  C_STEP="" C_OK="" C_WARN="" C_ERR="" C_HEAD="" C_END=""
fi
step() { echo "${C_STEP}[*] $*${C_END}"; }
ok() { echo "${C_OK}[OK] $*${C_END}"; }
warn() { echo "${C_WARN}[!] $*${C_END}"; }
die() {
  echo "${C_ERR}[!] 构建失败：$*${C_END}" >&2
  exit 1
}

usage() { sed -n '2,11p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; }

# 前端源码文件列表（相对路径，NUL 分隔）。与 ps1 的排除目录一致，大小写敏感。
git_files() { (cd "$1" && git ls-files -co --exclude-standard -z 2>/dev/null) || true; }
walk_files() {
  (cd "$1" && find . -type d \( -name node_modules -o -name dist -o -name .turbo -o -name .cache -o -name .git \) -prune \
    -o -type f -print0 | sed -z 's|^\./||')
}

# web_source_hash 与 build-release.ps1 的 Get-WebSourceHash 算法相同：
# 文件按相对路径字节序排序，每个文件一行 "<sha256>  <相对路径>\n"，再对全部行求 SHA256。
web_source_hash() {
  local dir=$1 lister=walk_files
  if [ "$(git_files "$dir" | tr -cd '\0' | wc -c)" -gt 0 ]; then
    lister=git_files
  fi
  "$lister" "$dir" |
    { grep -zvE '(^|/)(node_modules|dist|\.turbo|\.cache|\.git)/' || true; } |
    LC_ALL=C sort -z |
    (
      cd "$dir"
      while IFS= read -r -d '' f; do
        if [ -f "$f" ]; then printf '%s\0' "$f"; fi
      done
    ) |
    (cd "$dir" && xargs -0 -r sha256sum --) |
    sed -E 's/^([0-9a-f]{64}) [ *]/\1  /' |
    sha256sum | cut -d' ' -f1
}

build_web() {
  local hash stamp=""
  hash=$(web_source_hash "$WEB_DIR")
  if [ -f "$STAMP_FILE" ]; then stamp=$(tr -d '\r\n ' <"$STAMP_FILE"); fi
  if [ "$FORCE" != 1 ] && [ -f "$EMBED_DIR/index.html" ] && [ "$stamp" = "$hash" ]; then
    ok "前端源码没有变化，跳过前端构建（--force 可强制重建）"
    return 0
  fi
  if [ ! -d "$WEB_DIR/node_modules" ]; then
    step "安装前端依赖：pnpm install --frozen-lockfile"
    (cd "$WEB_DIR" && pnpm install --frozen-lockfile) || die "pnpm install 失败"
  fi
  rm -f "$STAMP_FILE"
  step "构建前端：pnpm build:embed"
  (cd "$WEB_DIR" && pnpm build:embed) || die "前端构建失败"
  # 构建过程可能重新生成类型声明文件，以构建后的源码为准
  printf '%s' "$(web_source_hash "$WEB_DIR")" >"$STAMP_FILE"
  ok "前端已构建：pkg/yuconsoleassets/dist"
}

# move_locked 让出目标路径：能删就删；Windows 上文件被运行中的程序占用时改名为 .old。
move_locked() {
  local path=$1 old
  [ -e "$path" ] || return 0
  rm -f "$path" 2>/dev/null && return 0
  old="$path.old"
  rm -f "$old" 2>/dev/null || old="$path.$(date +%Y%m%d%H%M%S).old"
  mv "$path" "$old" || die "无法替换 $path"
  warn "$(basename "$path") 正在运行，旧文件已改名为 $(basename "$old")，重启程序后生效"
}

# build_exe <GOOS> <GOARCH> <输出路径> <版本>：Windows 目标先生成图标与版本信息资源。
build_exe() {
  local goos=$1 goarch=$2 out=$3 version=$4 syso="" rc=0
  if [ "$goos" = windows ]; then
    syso="$REPO_ROOT/rsrc_windows_$goarch.syso"
    (cd "$REPO_ROOT" && go run ./scripts/winres -version "$version" -arch "$goarch" -out "$syso") || die "生成 Windows 资源失败"
  fi
  mkdir -p "$(dirname "$out")"
  (cd "$REPO_ROOT" && CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch \
    go build -trimpath -ldflags "-s -w -X $VERSION_VAR=$version" -o "$out.tmp" .) || rc=$?
  if [ -n "$syso" ]; then rm -f "$syso"; fi
  [ "$rc" -eq 0 ] || die "go build 失败（$goos/$goarch）"
  move_locked "$out"
  mv "$out.tmp" "$out"
}

default_version() {
  local sha
  sha=$(git -C "$REPO_ROOT" rev-parse --short HEAD 2>/dev/null) || {
    echo dev
    return
  }
  if [ -n "$(git -C "$REPO_ROOT" status --porcelain --untracked-files=no 2>/dev/null)" ]; then
    echo "dev-$sha-dirty"
  else
    echo "dev-$sha"
  fi
}

human_size() { awk -v b="$1" 'BEGIN { printf "%8.1f MB", b / 1048576 }'; }

release() {
  local version=$1 dist="$REPO_ROOT/dist/$1" artifacts=() name base stage
  mkdir -p "$dist"
  if [[ ",$TARGETS," == *",windows,"* ]]; then
    name="minio-yu-$version-windows-amd64.exe"
    step "编译 windows/amd64 → $name"
    build_exe windows amd64 "$dist/$name" "$version"
    artifacts+=("$name")
  fi
  if [[ ",$TARGETS," == *",linux,"* ]]; then
    base="minio-yu-$version-linux-amd64"
    stage="$dist/.stage"
    step "编译 linux/amd64 → $base.tar.gz"
    rm -rf "$stage"
    mkdir -p "$stage/$base"
    build_exe linux amd64 "$stage/$base/minio-yu" "$version"
    sed "s/{{VERSION}}/$version/g" "$LINUX_README" | tr -d '\r' >"$stage/$base/README.md"
    # 权限写进归档：Git Bash 下 NTFS 文件取不到可执行位
    local tar_opts=(--no-recursion --owner=root:0 --group=root:0 -C "$stage")
    tar -cf "$stage/$base.tar" "${tar_opts[@]}" --mode=755 "$base" "$base/minio-yu"
    tar -rf "$stage/$base.tar" "${tar_opts[@]}" --mode=644 "$base/README.md"
    gzip -9 -n -c "$stage/$base.tar" >"$dist/$base.tar.gz"
    rm -rf "$stage"
    artifacts+=("$base.tar.gz")
  fi
  (
    cd "$dist"
    printf '%s\n' "${artifacts[@]}" | LC_ALL=C sort | while IFS= read -r f; do
      sha256sum -- "$f" | sed -E 's/^([0-9a-f]{64}) [ *]/\1  /'
    done >SHA256SUMS.txt
  )
  ok "发布物：$dist"
  for f in "${artifacts[@]}" SHA256SUMS.txt; do
    printf '      %-48s %s\n' "$f" "$(human_size "$(wc -c <"$dist/$f")")"
  done
}

main() {
  while [ $# -gt 0 ]; do
    case $1 in
      --version) VERSION=${2:-}; shift 2 || die "--version 需要版本号" ;;
      --version=*) VERSION=${1#*=}; shift ;;
      --quick) QUICK=1; shift ;;
      --force) FORCE=1; shift ;;
      --web-only) WEB_ONLY=1; shift ;;
      --skip-web) SKIP_WEB=1; shift ;;
      --targets) TARGETS=${2:-}; shift 2 || die "--targets 需要平台列表" ;;
      --targets=*) TARGETS=${1#*=}; shift ;;
      -h | --help) usage; exit 0 ;;
      -*) die "未知参数：$1（--help 查看用法）" ;;
      *) VERSION=$1; shift ;;
    esac
  done

  TARGETS=$(echo "$TARGETS" | tr 'A-Z' 'a-z' | tr -d ' ')
  local t
  for t in ${TARGETS//,/ }; do
    case $t in windows | linux) ;; *) die "不支持的目标平台：$t（可选 windows、linux）" ;; esac
  done
  [ -n "$VERSION" ] || VERSION=$(default_version)
  [[ "$VERSION" =~ ^[0-9A-Za-z][0-9A-Za-z._+-]*$ ]] || die "版本号只能包含字母、数字和 . _ + -：$VERSION"
  echo "${C_HEAD}MinIO Yu 构建  版本 $VERSION${C_END}"

  local start=$SECONDS
  if [ "$WEB_ONLY" = 1 ]; then
    build_web
    return
  fi
  if [ "$SKIP_WEB" = 1 ]; then
    [ -f "$EMBED_DIR/index.html" ] || die "缺少前端产物 pkg/yuconsoleassets/dist/index.html：去掉 --skip-web 让脚本构建前端"
    ok "使用现有前端产物（--skip-web）"
  else
    build_web
  fi

  if [ "$QUICK" = 1 ]; then
    local goos ext="" out
    goos=$(go env GOOS)
    [ "$goos" = windows ] && ext=".exe"
    out="$REPO_ROOT/dist/local/minio-yu$ext"
    step "编译 $goos/amd64 → dist/local/minio-yu$ext"
    build_exe "$goos" amd64 "$out" "$VERSION"
    ok "完成：$out"
  else
    release "$VERSION"
  fi
  ok "用时 $((SECONDS - start)) 秒"
}

# 被 source 时只定义函数（供测试与 yu.sh 复用）
if [ "${BASH_SOURCE[0]}" = "$0" ]; then
  main "$@"
fi
