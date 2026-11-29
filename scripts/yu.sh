#!/usr/bin/env bash
# MinIO Yu 快捷菜单（Linux；Git Bash 下可用于构建和调试）：环境检查、构建、运行、systemd 服务管理与日常维护。
# 菜单编号、-Run 动作名与 Windows 的 scripts/yu.ps1 一致（Linux 没有 13 桌面快捷方式，多一个 Stop 停止后台运行）。
#
# 用法:
#   scripts/yu.sh                                    # 菜单
#   scripts/yu.sh -Run BuildExe                      # 非交互执行一个动作，跑完即退，返回退出码
#   scripts/yu.sh -Run ServiceStart --home /opt/minio-yu
#
# 参数（也可以写成 --run / --home / --exe / --version / --log-file）:
#   -Run <动作>   -HomeDir <运行目录，默认 <仓库>/run>   -Exe <程序路径，默认 dist/local/minio-yu>
#   -Version <打包发布的版本号>   -LogFile <日志文件，默认 scripts/logs/yu-<时间>.log>

if [ "${BASH_VERSINFO[0]:-0}" -lt 4 ]; then
  echo "yu.sh 需要 bash 4 或更高版本" >&2
  return 1 2>/dev/null || exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(dirname "$SCRIPT_DIR")"
BUILD_SCRIPT="$SCRIPT_DIR/build-release.sh"
WEB_DIR="$REPO_ROOT/web-console"
SERVICE_NAME=minio-yu

IS_WINDOWS=0
EXE_EXT=""
case "$(uname -s 2>/dev/null)" in MINGW* | MSYS* | CYGWIN*) IS_WINDOWS=1 EXE_EXT=.exe ;; esac

RUN_ACTION=""
HOME_DIR=""
EXE=""
VERSION=""
LOG_FILE=""
LOG_PATH=""
INTERACTIVE=0

# 动作名 → 说明。菜单与 -Run 共用，函数名为 yu_<动作>。
ACTIONS=(CheckEnv InstallDeps BuildWeb BuildExe Release Run Stop Dev Open
  ServiceStart ServiceStop ServiceRestart ServiceStatus ServiceInstall ServiceUninstall
  AutostartOn AutostartOff Logs ResetPassword Backup Update)
declare -A ACTION_TITLES=(
  [CheckEnv]='环境自检' [InstallDeps]='安装或修复依赖' [BuildWeb]='构建前端' [BuildExe]='构建程序'
  [Release]='打包发布' [Run]='后台运行' [Stop]='停止后台运行' [Dev]='开发模式' [Open]='打开控制台'
  [ServiceStart]='启动服务' [ServiceStop]='停止服务' [ServiceRestart]='重启服务' [ServiceStatus]='服务状态'
  [ServiceInstall]='安装服务' [ServiceUninstall]='卸载服务' [AutostartOn]='开启开机自启'
  [AutostartOff]='关闭开机自启' [Logs]='查看实时日志' [ResetPassword]='重置管理员密码'
  [Backup]='备份配置' [Update]='更新代码'
)
declare -A MENU_KEYS=(
  [1]=CheckEnv [2]=InstallDeps [3]=BuildWeb [4]=BuildExe [5]=Release [6]=Run
  [7]=Dev [8]=Open [9]=Logs [10]=ResetPassword [11]=Backup [12]=Update
)
declare -A SERVICE_KEYS=(
  [s]=ServiceStart [p]=ServiceStop [r]=ServiceRestart [v]=ServiceStatus
  [i]=ServiceInstall [u]=ServiceUninstall [a]=AutostartToggle
)

if [ -t 1 ]; then
  C_STEP=$'\033[36m' C_OK=$'\033[32m' C_WARN=$'\033[33m' C_ERR=$'\033[31m' C_HEAD=$'\033[35m' C_DIM=$'\033[90m' C_END=$'\033[0m'
else
  C_STEP="" C_OK="" C_WARN="" C_ERR="" C_HEAD="" C_DIM="" C_END=""
fi

# ── 输出与日志 ────────────────────────────────────────

log_line() { if [ -n "$LOG_PATH" ]; then printf '%s\n' "$1" >>"$LOG_PATH"; fi; }
line() { # line <文本> [颜色]：显示并写入日志
  if [ -n "${2:-}" ]; then printf '%s%s%s\n' "$2" "$1" "$C_END"; else printf '%s\n' "$1"; fi
  log_line "$1"
}
step() { line "[*] $*" "$C_STEP"; }
ok() { line "[OK] $*" "$C_OK"; }
warn() { line "[!] $*" "$C_WARN"; }
fail() { line "[!] $*" "$C_ERR"; }

CHECK_OK=0 CHECK_FAIL=0 CHECK_WARN=0
# check 输出一项检查结果：ok ✓、fail ✗、warn !（不算失败）、info ·。
check() {
  local mark color
  case $1 in
    ok) mark='✓' color=$C_OK CHECK_OK=$((CHECK_OK + 1)) ;;
    fail) mark='✗' color=$C_ERR CHECK_FAIL=$((CHECK_FAIL + 1)) ;;
    warn) mark='!' color=$C_WARN CHECK_WARN=$((CHECK_WARN + 1)) ;;
    *) mark='·' color=$C_DIM ;;
  esac
  line "  [$mark] $2" "$color"
  if [ -n "${3:-}" ]; then line "        $3" "$C_DIM"; fi
  return 0
}

trim() {
  local s=${1:-}
  s=${s#"${s%%[![:space:]]*}"}
  s=${s%"${s##*[![:space:]]}"}
  printf '%s' "$s"
}

line_color() {
  case $(trim "$1") in
    '[OK]'* | '[✓]'*) printf '%s' "$C_OK" ;;
    '[*]'*) printf '%s' "$C_STEP" ;;
    '[!] 构建失败'* | '错误'* | '[✗]'*) printf '%s' "$C_ERR" ;;
    '[!]'*) printf '%s' "$C_WARN" ;;
  esac
}

# run_logged 运行外部命令，输出（含 stderr）同时显示并写入日志；返回命令的退出码。
run_logged() {
  local l
  "$@" 2>&1 | while IFS= read -r l || [ -n "$l" ]; do
    l=${l%$'\r'}
    line "$l" "$(line_color "$l")"
  done
  return "${PIPESTATUS[0]}"
}

# run_interruptible 在前台运行命令：Ctrl+C 只结束该命令，回到菜单。
run_interruptible() {
  local rc
  trap ':' INT
  "$@"
  rc=$?
  trap - INT
  return "$rc"
}

confirm() { # confirm <问题> <默认 y|n>
  local a def=${2:-n} choices='(y/N)'
  [ "$def" = y ] && choices='(Y/n)'
  read -r -p "$1 $choices " a || return 1
  a=$(trim "$a")
  [ -n "$a" ] || a=$def
  [[ $a == [yY]* ]]
}

init_log() {
  local path=${LOG_FILE:-$SCRIPT_DIR/logs/yu-$(date +%Y%m%d-%H%M%S).log}
  path=$(abs_path "$path")
  mkdir -p "$(dirname "$path")"
  LOG_PATH=$path
  local what=菜单
  [ -n "$RUN_ACTION" ] && what="-Run $RUN_ACTION"
  log_line "=== yu.sh $what  $(date '+%Y-%m-%d %H:%M:%S')  home=$HOME_DIR  exe=$EXE ==="
}

abs_path() {
  local p=${1:-}
  case $p in
    /* | [A-Za-z]:[\\/]*) ;;
    *) p="$PWD/$p" ;;
  esac
  [ "$p" = / ] || p=${p%/}
  printf '%s' "$p"
}

# ── 动作名与菜单 ──────────────────────────────────────

is_action() {
  local a
  for a in "${ACTIONS[@]}"; do [ "$a" = "${1:-}" ] && return 0; done
  return 1
}
action_title() { printf '%s' "${ACTION_TITLES[${1:-}]:-}"; }

resolve_run_action() {
  local a want=${1,,}
  for a in "${ACTIONS[@]}"; do
    if [ "${a,,}" = "$want" ]; then
      echo "$a"
      return 0
    fi
  done
  return 1
}
resolve_menu_action() {
  local k
  k=$(trim "${1:-}")
  k=${k,,}
  [ -n "$k" ] && [ -n "${MENU_KEYS[$k]+x}" ] && echo "${MENU_KEYS[$k]}"
}
resolve_service_action() {
  local k
  k=$(trim "${1:-}")
  k=${k,,}
  [ -n "$k" ] && [ -n "${SERVICE_KEYS[$k]+x}" ] && echo "${SERVICE_KEYS[$k]}"
}

# hint 返回菜单里执行某个动作的入口（菜单 6、S → s）。
hint() {
  local a=${1:-} k
  [ "$a" = Stop ] && a=Run
  for k in "${!MENU_KEYS[@]}"; do
    if [ "${MENU_KEYS[$k]}" = "$a" ]; then
      echo "菜单 $k"
      return
    fi
  done
  for k in "${!SERVICE_KEYS[@]}"; do
    if [ "${SERVICE_KEYS[$k]}" = "$a" ]; then
      echo "S → $k"
      return
    fi
  done
  echo "yu.sh -Run $a"
}

# ── 配置与实例 ────────────────────────────────────────

# env_value 按 minio-yu 的规则读取 config.env（# 注释、export 前缀、成对引号、后出现的覆盖前面的）；没有该键时返回 1。
env_value() {
  local file=${1:-} want=${2:-} raw l key val q result="" found=1 first=1
  [ -f "$file" ] || return 1
  while IFS= read -r raw || [ -n "$raw" ]; do
    if [ "$first" = 1 ]; then
      raw=${raw#$'\xef\xbb\xbf'}
      first=0
    fi
    l=$(trim "${raw%$'\r'}")
    [ -n "$l" ] || continue
    [ "${l:0:1}" = '#' ] && continue
    [ "${l:0:7}" = 'export ' ] && l=$(trim "${l:7}")
    case $l in *=*) ;; *) continue ;; esac
    key=$(trim "${l%%=*}")
    [ -n "$key" ] || continue
    val=$(trim "${l#*=}")
    if [ ${#val} -ge 2 ]; then
      q=${val:0:1}
      if { [ "$q" = '"' ] || [ "$q" = "'" ]; } && [ "${val: -1}" = "$q" ]; then
        val=${val:1:${#val}-2}
      fi
    fi
    if [ "$key" = "$want" ]; then
      result=$val
      found=0
    fi
  done <"$file"
  printf '%s' "$result"
  return "$found"
}

# local_url 把监听地址换成本机可访问的网址：未指定、0.0.0.0、回环地址都换成 127.0.0.1。
local_url() {
  local addr=${1:-0.0.0.0:9001} re='^(\[[^]]*\]|[^:]*):([0-9]+)$' host port
  if ! [[ $addr =~ $re ]]; then
    echo "http://127.0.0.1:9001"
    return
  fi
  host=${BASH_REMATCH[1]}
  port=${BASH_REMATCH[2]}
  host=${host#[}
  host=${host%]}
  case $host in
    '' | 0.0.0.0 | :: | localhost | ::1 | 127.*) echo "http://127.0.0.1:$port" ;;
    *:*) echo "http://[$host]:$port" ;;
    *) echo "http://$host:$port" ;;
  esac
}

address_port() {
  local re=':([0-9]+)$'
  if [[ ${1:-} =~ $re ]]; then echo "${BASH_REMATCH[1]}"; else echo "${2:-}"; fi
}

config_file() { printf '%s' "$HOME_DIR/config.env"; }
web_address() {
  local v
  v=$(env_value "$(config_file)" YU_WEB_ADDRESS)
  echo "${v:-0.0.0.0:9001}"
}
api_address() {
  local v
  v=$(env_value "$(config_file)" MINIO_ADDRESS)
  echo "${v:-0.0.0.0:9000}"
}
configured_url() { local_url "$(web_address)"; }

json_field() { sed -nE 's/.*"'"${2:-}"'"[[:space:]]*:[[:space:]]*"?([^",}]*)"?.*/\1/p' <<<"${1:-}" | head -n 1; }

http_get() { # http_get <网址> [超时秒数]：输出响应体
  if command -v curl >/dev/null 2>&1; then
    curl -fsS --max-time "${2:-2}" --noproxy '*' "$1" 2>/dev/null
  elif command -v wget >/dev/null 2>&1; then
    wget -qO- -T "${2:-2}" --no-proxy "$1" 2>/dev/null
  else
    return 127
  fi
}

# instance_info 请求 <网址>/api/launcher/ping；是 minio-yu 时输出 ping 结果（mode、initialized 等）。
instance_info() {
  local body
  body=$(http_get "${1%/}/api/launcher/ping" "${2:-2}") || return 1
  [ "$(json_field "$body" app)" = minio-yu ] || return 1
  printf '%s' "$body"
}

wait_instance() { # wait_instance <网址> <秒数>
  local end=$((SECONDS + $2)) info
  while [ "$SECONDS" -lt "$end" ]; do
    if info=$(instance_info "$1" 1); then
      printf '%s' "$info"
      return 0
    fi
    sleep 0.5
  done
  return 1
}

format_mode() {
  case ${1:-} in desktop) echo 桌面程序 ;; foreground) echo 直接运行 ;; service) echo 系统服务 ;; *) echo "${1:-}" ;; esac
}

# remote_hint 监听所有网卡时提示其他电脑访问用的网址。
remote_hint() {
  [ "$IS_WINDOWS" = 1 ] && return 0
  local addr ip
  addr=$(web_address)
  case ${addr%:*} in '' | 0.0.0.0 | '[::]') ;; *) return 0 ;; esac
  ip=$(hostname -I 2>/dev/null | awk '{print $1}')
  if [ -n "$ip" ]; then line "    其他电脑访问：http://$ip:$(address_port "$addr" 9001)" "$C_DIM"; fi
}

# ── 后台运行 ──────────────────────────────────────────

pid_file() { printf '%s' "$HOME_DIR/yu-run.pid"; }

# bg_pid 输出由本脚本后台启动、仍在运行的进程号。
bg_pid() {
  local f pid
  f=$(pid_file)
  [ -f "$f" ] || return 1
  pid=$(tr -dc '0-9' <"$f")
  [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null || return 1
  echo "$pid"
}

# ── 系统服务（systemd） ───────────────────────────────

service_supported() { [ "$IS_WINDOWS" = 0 ] && command -v systemctl >/dev/null 2>&1; }

SVC_INSTALLED=0 SVC_RUNNING=0 SVC_AUTOSTART=0
service_state() {
  SVC_INSTALLED=0 SVC_RUNNING=0 SVC_AUTOSTART=0
  service_supported || return 0
  [ "$(systemctl show -p LoadState --value "$SERVICE_NAME.service" 2>/dev/null)" = loaded ] || return 0
  SVC_INSTALLED=1
  [ "$(systemctl is-active "$SERVICE_NAME" 2>/dev/null)" = active ] && SVC_RUNNING=1
  [ "$(systemctl is-enabled "$SERVICE_NAME" 2>/dev/null)" = enabled ] && SVC_AUTOSTART=1
  return 0
}

format_service_state() { # 先调用 service_state
  if ! service_supported; then
    echo '不支持（需要 Linux + systemd）'
  elif [ "$SVC_INSTALLED" = 0 ]; then
    echo 未安装
  else
    local run=已停止 auto=关
    [ "$SVC_RUNNING" = 1 ] && run=运行中
    [ "$SVC_AUTOSTART" = 1 ] && auto=开
    echo "已安装，$run，开机自启：$auto"
  fi
}

as_root() {
  if [ "$IS_WINDOWS" = 1 ] || [ "$(id -u)" = 0 ]; then
    "$@"
  elif command -v sudo >/dev/null 2>&1; then
    sudo "$@"
  else
    echo "[!] 需要 root 权限：请用 root 用户运行，或安装 sudo"
    return 1
  fi
}

exe_service() { run_logged as_root "$EXE" service "$1" --home "$HOME_DIR"; }

require_service() {
  service_supported && return 0
  if [ "$IS_WINDOWS" = 1 ]; then
    fail '这是 Git Bash：Windows 上请用 scripts\yu.bat 管理系统服务'
  else
    fail '没有找到 systemctl：系统服务需要 systemd'
  fi
  return 1
}

require_exe() {
  [ -f "$EXE" ] && return 0
  fail "找不到 $EXE，请先构建（$(hint BuildExe)）"
  return 1
}

require_initialized() {
  [ -f "$(config_file)" ] && return 0
  fail "尚未初始化（$HOME_DIR 下没有 config.env）：先运行（$(hint Run)）完成初始化，或执行 $EXE setup --home $HOME_DIR"
  return 1
}

# require_no_direct_instance 同一目录（同一端口）已有直接运行的实例时不能再启动系统服务。
require_no_direct_instance() {
  local url info mode
  url=$(configured_url)
  info=$(instance_info "$url") || return 0
  mode=$(json_field "$info" mode)
  [ "$mode" = service ] && return 0
  if bg_pid >/dev/null; then
    fail "MinIO Yu 正在后台运行并使用 $url，请先停止它（$(hint Stop)）"
  else
    fail "$(format_mode "$mode")的 MinIO Yu 正在使用 $url，请先退出它再启动系统服务"
  fi
  return 1
}

# ── 环境检查 ──────────────────────────────────────────

tool_version() { # tool_version <命令> <参数> <正则（第一个分组为版本号）>；没有该命令时返回 1
  command -v "$1" >/dev/null 2>&1 || return 1
  local out
  # shellcheck disable=SC2086
  out=$("$1" $2 2>&1)
  if [[ $out =~ $3 ]]; then echo "${BASH_REMATCH[1]}"; fi
  return 0
}

# version_ge <实际> <最低>：实际版本 ≥ 最低版本时返回 0（按数字逐段比较）。
version_ge() {
  local re='^[0-9]+(\.[0-9]+)*' i a b
  [[ ${1:-} =~ $re ]] || return 1
  local IFS=.
  local -a x=(${BASH_REMATCH[0]}) y=(${2:-0})
  for ((i = 0; i < 4; i++)); do
    a=$((10#${x[i]:-0}))
    b=$((10#${y[i]:-0}))
    ((a > b)) && return 0
    ((a < b)) && return 1
  done
  return 0
}

check_tool() { # check_tool <名称> <命令> <参数> <正则> <最低版本>
  local v
  if ! v=$(tool_version "$2" "$3" "$4"); then
    check fail "$1 未安装（需要 ≥ $5）" "$(hint InstallDeps) 查看安装方法"
  elif [ -n "$v" ] && version_ge "$v" "$5"; then
    check ok "$1 $v"
  else
    check fail "$1 ${v:-版本未知} 版本过低（需要 ≥ $5）" "$(hint InstallDeps) 查看升级方法"
  fi
}

# port_owner 端口被监听时输出占用者（进程名与 PID，取不到时为「未知进程」）。
port_owner() {
  local p=$1 out pid name
  if [ "$IS_WINDOWS" = 1 ]; then
    pid=$(netstat -ano 2>/dev/null | tr -d '\r' | awk -v p=":$p" '$1 == "TCP" && $4 == "LISTENING" && substr($2, length($2) - length(p) + 1) == p { print $5; exit }')
    [ -n "$pid" ] || return 1
    name=$(tasklist //FI "PID eq $pid" //FO CSV //NH 2>/dev/null | head -n 1 | cut -d'"' -f2)
    echo "${name:-未知进程}（PID $pid）"
    return 0
  fi
  if command -v ss >/dev/null 2>&1; then
    out=$(ss -ltnp 2>/dev/null | awk -v p="$p" 'NR > 1 { n = split($4, a, ":"); if (a[n] == p) { print; exit } }')
    [ -n "$out" ] || return 1
    name=$(sed -nE 's/.*users:\(\("([^"]+)",pid=([0-9]+).*/\1（PID \2）/p' <<<"$out")
    echo "${name:-未知进程}"
    return 0
  fi
  if (exec 3<>"/dev/tcp/127.0.0.1/$p") 2>/dev/null; then
    echo 未知进程
    return 0
  fi
  return 1
}

disk_free_kb() {
  local d=$1
  while [ ! -d "$d" ]; do d=$(dirname "$d"); done
  df -Pk "$d" 2>/dev/null | awk 'NR == 2 { print $4 }'
}

# ── 动作 ──────────────────────────────────────────────

yu_CheckEnv() {
  local url info running=0 name port owner kb gb
  CHECK_OK=0 CHECK_FAIL=0 CHECK_WARN=0
  step '环境自检'
  check_tool Go go version 'go([0-9]+\.[0-9]+(\.[0-9]+)?)' 1.24
  check_tool Node.js node --version 'v([0-9]+\.[0-9]+\.[0-9]+)' 18.12
  check_tool pnpm pnpm --version '([0-9]+\.[0-9]+\.[0-9]+)' 9.0.2
  check_tool Git git --version '([0-9]+\.[0-9]+\.[0-9]+)' 2.0
  if ! command -v curl >/dev/null 2>&1 && ! command -v wget >/dev/null 2>&1; then
    check warn '没有 curl 或 wget' '无法检测 MinIO Yu 是否在运行，请安装 curl'
  fi
  if [ -d "$WEB_DIR/node_modules" ]; then check ok '前端依赖已安装'; else check warn '前端依赖未安装' "构建前端前需要安装：$(hint InstallDeps)"; fi
  if [ -f "$EXE" ]; then
    check ok "已构建：$EXE（$("$EXE" version 2>/dev/null | head -n 1 | tr -d '\r')）"
  else
    check warn "尚未构建 $EXE" "$(hint BuildExe) 构建"
  fi

  url=$(configured_url)
  info=$(instance_info "$url") && running=1
  for name in Web S3; do
    if [ "$name" = Web ]; then port=$(address_port "$(web_address)" 9001); else port=$(address_port "$(api_address)" 9000); fi
    if ! owner=$(port_owner "$port"); then
      check ok "$name 端口 $port 空闲"
    elif [ "$running" = 1 ]; then
      check ok "$name 端口 $port 由正在运行的 MinIO Yu 使用（$(format_mode "$(json_field "$info" mode)")）"
    else
      check fail "$name 端口 $port 被 $owner 占用" "修改 $(config_file) 中的 YU_WEB_ADDRESS / MINIO_ADDRESS，或停止占用端口的程序"
    fi
  done
  kb=$(disk_free_kb "$HOME_DIR")
  if [ -n "$kb" ]; then
    gb=$(awk -v k="$kb" 'BEGIN { printf "%.1f", k / 1048576 }')
    if [ "$kb" -ge 2097152 ]; then check ok "磁盘剩余 $gb GB（$HOME_DIR 所在分区）"; else check fail "磁盘只剩 $gb GB（至少 2 GB）"; fi
  fi
  service_state
  check info "系统服务 $SERVICE_NAME：$(format_service_state)"
  if [ "$running" = 1 ]; then
    check info "MinIO Yu 运行中（$(format_mode "$(json_field "$info" mode)")）：$url"
  else
    check info "MinIO Yu 未运行（配置的网址 $url）"
  fi

  local color=$C_OK
  [ "$CHECK_FAIL" -gt 0 ] && color=$C_ERR
  line "通过 $CHECK_OK 项，未通过 $CHECK_FAIL 项，提醒 $CHECK_WARN 项" "$color"
  [ "$CHECK_FAIL" -eq 0 ]
}

# install_command <go|node>：本机包管理器的安装命令
install_command() {
  if [ "$IS_WINDOWS" = 1 ]; then
    case $1 in go) echo 'winget install -e --id GoLang.Go' ;; node) echo 'winget install -e --id OpenJS.NodeJS.LTS' ;; esac
    return
  fi
  local pm go node
  for pm in apt-get dnf yum pacman zypper apk brew; do command -v "$pm" >/dev/null 2>&1 && break; pm=""; done
  case $pm in
    apt-get) go='sudo apt-get install -y golang-go' node='sudo apt-get install -y nodejs npm' ;;
    dnf | yum) go="sudo $pm install -y golang" node="sudo $pm install -y nodejs npm" ;;
    pacman) go='sudo pacman -S --needed go' node='sudo pacman -S --needed nodejs npm' ;;
    zypper) go='sudo zypper install -y go' node='sudo zypper install -y nodejs npm' ;;
    apk) go='sudo apk add go' node='sudo apk add nodejs npm' ;;
    brew) go='brew install go' node='brew install node' ;;
    *) return 1 ;;
  esac
  if [ "$1" = go ]; then echo "$go"; else echo "$node"; fi
}

yu_InstallDeps() {
  local missing=0 v cmd
  v=$(tool_version go version 'go([0-9]+\.[0-9]+(\.[0-9]+)?)')
  if [ -n "$v" ] && version_ge "$v" 1.24; then
    ok "Go $v 已安装"
  else
    missing=1
    fail "需要 Go ≥ 1.24（当前：${v:-未安装}）"
    if cmd=$(install_command go); then line "    安装：$cmd" "$C_DIM"; fi
    line '    发行版自带的 Go 常常低于 1.24，此时用官方安装包：https://go.dev/dl/（解压到 /usr/local，把 /usr/local/go/bin 加入 PATH）' "$C_DIM"
  fi
  v=$(tool_version node --version 'v([0-9]+\.[0-9]+\.[0-9]+)')
  if [ -n "$v" ] && version_ge "$v" 18.12; then
    ok "Node.js $v 已安装"
  else
    missing=1
    fail "需要 Node.js ≥ 18.12（当前：${v:-未安装}）"
    if cmd=$(install_command node); then line "    安装：$cmd" "$C_DIM"; fi
    line '    版本不够时用官方安装包或 NodeSource：https://nodejs.org/' "$C_DIM"
  fi
  if [ "$missing" = 1 ]; then
    warn "装好后重新打开终端，再执行一次「$(action_title InstallDeps)」（$(hint InstallDeps)）"
    return 1
  fi

  v=$(tool_version pnpm --version '([0-9]+\.[0-9]+\.[0-9]+)')
  if [ -n "$v" ] && version_ge "$v" 9.0.2; then
    ok "pnpm $v 已安装"
  else
    step '安装 pnpm：npm install -g pnpm@9'
    if ! run_logged npm install -g pnpm@9; then
      fail '安装 pnpm 失败：没有权限写 npm 全局目录时，执行 sudo npm install -g pnpm@9，或 corepack enable'
      return 1
    fi
    hash -r
  fi
  step '安装前端依赖：pnpm install --frozen-lockfile'
  local rc=0
  (cd "$WEB_DIR" && run_logged pnpm install --frozen-lockfile) || rc=$?
  if [ "$rc" -ne 0 ]; then
    fail "前端依赖安装失败（退出码 $rc）"
    return "$rc"
  fi
  ok '依赖已就绪'
}

yu_BuildWeb() { run_logged bash "$BUILD_SCRIPT" --web-only --force; }

yu_BuildExe() { run_logged bash "$BUILD_SCRIPT" --quick; }

yu_Release() {
  local v=$VERSION
  if [ -z "$v" ] && [ "$INTERACTIVE" = 1 ]; then
    read -r -p '版本号（如 v1.0.0，直接回车使用 dev-<提交号>）：' v
    v=$(trim "$v")
  fi
  if [ -n "$v" ]; then run_logged bash "$BUILD_SCRIPT" --version "$v"; else run_logged bash "$BUILD_SCRIPT"; fi
}

yu_Run() {
  local url info pid out rc
  if [ ! -f "$EXE" ]; then
    step '还没有构建程序，先构建'
    yu_BuildExe || return
  fi
  url=$(configured_url)
  if info=$(instance_info "$url"); then
    if pid=$(bg_pid); then
      ok "MinIO Yu 已在后台运行（PID $pid）：$url"
      if [ "$INTERACTIVE" = 1 ] && confirm '停止它？' n; then
        yu_Stop
        return
      fi
    else
      ok "MinIO Yu 已在运行（$(format_mode "$(json_field "$info" mode)")）：$url"
    fi
    return 0
  fi
  if [ ! -f "$(config_file)" ] && [ "$INTERACTIVE" = 1 ] &&
    confirm '尚未初始化。现在在终端里设置管理员账号、密码和端口？（选 n 则启动网页初始化向导，只能在本机 127.0.0.1 打开）' y; then
    "$EXE" setup --home "$HOME_DIR"
    rc=$?
    if [ "$rc" -ne 0 ]; then
      fail "初始化失败（退出码 $rc）"
      return "$rc"
    fi
    url=$(configured_url)
  fi
  mkdir -p "$HOME_DIR/logs"
  out="$HOME_DIR/logs/run.out"
  step "后台运行：minio-yu run --home $HOME_DIR（输出写入 $out）"
  # setsid：脱离当前终端，菜单里按 Ctrl+C 或关闭终端都不会结束它
  if command -v setsid >/dev/null 2>&1; then
    setsid "$EXE" run --home "$HOME_DIR" >>"$out" 2>&1 </dev/null &
  else
    nohup "$EXE" run --home "$HOME_DIR" >>"$out" 2>&1 </dev/null &
  fi
  pid=$!
  echo "$pid" >"$(pid_file)"
  if ! info=$(wait_instance "$url" 60); then
    if kill -0 "$pid" 2>/dev/null; then
      fail "60 秒内没有在 $url 检测到 MinIO Yu（端口被占用时程序会改用其他端口），请查看 $out"
    else
      rm -f "$(pid_file)"
      fail "MinIO Yu 启动后退出了，最后的输出："
      tail -n 10 "$out" | while IFS= read -r l; do line "    $l" "$C_DIM"; done
    fi
    return 1
  fi
  if [ "$(json_field "$info" initialized)" = true ]; then
    ok "已在后台运行（PID $pid）：$url（停止：$(hint Stop) 或 yu.sh -Run Stop）"
    remote_hint
  else
    ok "已启动（PID $pid），首次使用请在本机浏览器打开 $url 完成初始化（远程服务器请用 $EXE setup --home $HOME_DIR 或 SSH 隧道）"
  fi
  return 0
}

yu_Stop() {
  local pid url info mode i
  url=$(configured_url)
  if ! pid=$(bg_pid); then
    rm -f "$(pid_file)"
    if info=$(instance_info "$url"); then
      mode=$(json_field "$info" mode)
      if [ "$mode" = service ]; then
        fail "MinIO Yu 由系统服务运行：用 $(hint ServiceStop) 停止"
      else
        fail "MinIO Yu（$(format_mode "$mode")）不是由本脚本启动的：请在启动它的终端里按 Ctrl+C"
      fi
      return 1
    fi
    ok 'MinIO Yu 没有在后台运行'
    return 0
  fi
  step "停止后台运行的 MinIO Yu（PID $pid）"
  if [ "$IS_WINDOWS" = 1 ]; then
    # Windows 程序收不到 SIGTERM：连同 minio 子进程一起结束
    taskkill //F //T //PID "$(cat "/proc/$pid/winpid" 2>/dev/null || echo "$pid")" >/dev/null 2>&1 || kill "$pid" 2>/dev/null
  else
    kill -TERM "$pid" 2>/dev/null
  fi
  for ((i = 0; i < 60; i++)); do
    kill -0 "$pid" 2>/dev/null || break
    sleep 0.5
  done
  if kill -0 "$pid" 2>/dev/null; then
    fail "30 秒内没有退出（PID $pid），可以执行 kill -9 $pid 强制结束"
    return 1
  fi
  rm -f "$(pid_file)"
  ok '已停止'
}

yu_Dev() {
  local url
  if [ ! -d "$WEB_DIR/node_modules" ]; then
    fail "前端依赖未安装，请先安装依赖（$(hint InstallDeps)）"
    return 1
  fi
  url=$(configured_url)
  if instance_info "$url" >/dev/null; then ok "后端已在运行：$url"; else yu_Run || return; fi
  step "启动前端开发服务器（Vite 热更新，接口转发到 $url），按 Ctrl+C 结束并返回"
  run_interruptible bash -c 'cd "$1" && VITE_PROXY_TARGET="$2" exec pnpm dev' _ "$WEB_DIR" "$url"
  ok "开发服务器已结束；后端仍在运行（停止：$(hint Stop)）"
}

open_browser() {
  if [ "$IS_WINDOWS" = 1 ]; then
    cmd //c start "" "$1" >/dev/null 2>&1
  elif [ "$(uname -s)" = Darwin ]; then
    open "$1" >/dev/null 2>&1
  elif { [ -n "${DISPLAY:-}" ] || [ -n "${WAYLAND_DISPLAY:-}" ]; } && command -v xdg-open >/dev/null 2>&1; then
    xdg-open "$1" >/dev/null 2>&1 &
  else
    return 1
  fi
}

yu_Open() {
  local url
  url=$(configured_url)
  if ! instance_info "$url" >/dev/null; then
    fail "MinIO Yu 没有在运行（$url）：可以先运行（$(hint Run)）或启动系统服务（$(hint ServiceStart)）"
    return 1
  fi
  if open_browser "$url/"; then ok "已在浏览器打开 $url"; else ok "没有图形界面，请在浏览器打开 $url"; fi
  remote_hint
}

yu_ServiceStart() {
  require_service && require_exe && require_initialized && require_no_direct_instance || return 1
  service_state
  if [ "$SVC_INSTALLED" = 0 ]; then
    step "服务尚未安装：先安装并启动，开机自启保持关闭（可用 $(hint AutostartToggle) 打开）"
    exe_service install || return
    exe_service disable || return
  elif [ "$SVC_RUNNING" = 1 ]; then
    ok '系统服务已在运行'
    return 0
  else
    exe_service start || return
  fi
  ok "系统服务已启动：$(configured_url)"
}

yu_ServiceStop() {
  require_service && require_exe || return 1
  service_state
  if [ "$SVC_INSTALLED" = 0 ]; then
    fail '系统服务未安装'
    return 1
  fi
  if [ "$SVC_RUNNING" = 0 ]; then
    ok '系统服务已是停止状态'
    return 0
  fi
  exe_service stop || return
  ok '系统服务已停止'
}

yu_ServiceRestart() {
  require_service && require_exe || return 1
  service_state
  if [ "$SVC_INSTALLED" = 0 ]; then
    fail '系统服务未安装'
    return 1
  fi
  exe_service restart || return
  ok "系统服务已重启：$(configured_url)"
}

yu_ServiceStatus() {
  local url info
  require_service || return 1
  if [ -f "$EXE" ]; then
    run_logged "$EXE" service status --home "$HOME_DIR" || return
  else
    service_state
    line "系统服务 $SERVICE_NAME：$(format_service_state)"
  fi
  url=$(configured_url)
  if info=$(instance_info "$url"); then
    line "网页入口: $url（$(format_mode "$(json_field "$info" mode)")，minio $(json_field "$info" minio)）"
  else
    line "网页入口: $url（未运行）"
  fi
}

yu_ServiceInstall() {
  require_service && require_exe && require_initialized && require_no_direct_instance || return 1
  exe_service install
}

yu_ServiceUninstall() {
  require_service && require_exe || return 1
  service_state
  if [ "$SVC_INSTALLED" = 0 ]; then
    ok '系统服务未安装，无需卸载'
    return 0
  fi
  exe_service uninstall
}

yu_AutostartOn() {
  require_service && require_exe && require_initialized || return 1
  exe_service enable || return
  service_state
  if [ "$SVC_RUNNING" = 0 ]; then line "服务会在下次开机时自动启动；现在启动请选 $(hint ServiceStart)" "$C_DIM"; fi
  return 0
}

yu_AutostartOff() {
  require_service && require_exe || return 1
  service_state
  if [ "$SVC_INSTALLED" = 0 ]; then
    ok '系统服务未安装，开机自启本来就是关闭的'
    return 0
  fi
  exe_service disable
}

yu_Logs() {
  local name=minio.log c path
  if [ "$INTERACTIVE" = 1 ]; then
    service_state
    local extra=""
    [ "$SVC_INSTALLED" = 1 ] && extra='  4) journalctl 系统服务'
    read -r -p "查看哪个日志？1) minio.log 文件存储（默认）  2) launcher.log 启动器  3) run.out 后台运行输出$extra：" c
    case $(trim "$c") in
      2) name=launcher.log ;;
      3) name=run.out ;;
      4)
        if [ "$SVC_INSTALLED" = 1 ]; then
          line '—— 正在实时显示 journalctl -u minio-yu，按 Ctrl+C 返回 ——' "$C_DIM"
          run_interruptible as_root journalctl -u "$SERVICE_NAME" -n 40 -f
          return 0
        fi
        ;;
    esac
  fi
  path="$HOME_DIR/logs/$name"
  if [ ! -f "$path" ]; then
    fail "日志文件不存在：$path（程序还没有在这个目录运行过？）"
    return 1
  fi
  if [ -t 0 ] && [ -t 1 ]; then
    line "—— 正在实时显示 $path，按 Ctrl+C 返回 ——" "$C_DIM"
    run_interruptible tail -n 40 -F "$path"
  else
    tail -n 40 "$path"
  fi
  return 0
}

yu_ResetPassword() {
  local rc
  require_exe && require_initialized || return 1
  step "重置管理员密码（$HOME_DIR）"
  # 不经过管道：minio-yu 要在终端里隐藏输入的密码
  if [ -w "$(config_file)" ]; then "$EXE" passwd --home "$HOME_DIR"; else as_root "$EXE" passwd --home "$HOME_DIR"; fi
  rc=$?
  if [ "$rc" -ne 0 ]; then
    fail "重置失败（退出码 $rc）"
    return "$rc"
  fi
  ok '已更新管理员密码'
  service_state
  if [ "$SVC_RUNNING" = 1 ]; then
    if [ "$INTERACTIVE" = 1 ] && confirm '系统服务正在运行，重启后新密码才生效。现在重启？' y; then
      yu_action ServiceRestart
      return
    fi
    warn "系统服务正在运行，重启服务（$(hint ServiceRestart)）后新密码生效"
  fi
  return 0
}

yu_Backup() {
  local cfg dir dst sudo_cmd=()
  cfg=$(config_file)
  if [ ! -f "$cfg" ]; then
    fail "找不到配置文件：$cfg"
    return 1
  fi
  dir="$HOME_DIR/backup"
  dst="$dir/config-$(date +%Y%m%d-%H%M%S).env"
  # /opt 下由 root 安装时配置文件只有 root 能读
  if [ ! -r "$cfg" ] || { [ -d "$dir" ] && [ ! -w "$dir" ]; } || { [ ! -d "$dir" ] && [ ! -w "$HOME_DIR" ]; }; then
    sudo_cmd=(as_root)
  fi
  if ! { "${sudo_cmd[@]}" mkdir -p "$dir" && "${sudo_cmd[@]}" cp -p "$cfg" "$dst" && "${sudo_cmd[@]}" chmod 600 "$dst"; }; then
    fail "备份失败：$dst"
    return 1
  fi
  ok "已备份到 $dst（内含管理员密码，请妥善保管）"
}

yu_Update() {
  local branch upstream before after rc=0
  branch=$(git -C "$REPO_ROOT" rev-parse --abbrev-ref HEAD 2>/dev/null)
  if ! upstream=$(git -C "$REPO_ROOT" rev-parse --abbrev-ref --symbolic-full-name '@{u}' 2>/dev/null) || [ -z "$upstream" ]; then
    fail "当前分支 $branch 没有上游分支，无法自动更新。设置方法：git branch --set-upstream-to=origin/<分支名>"
    return 1
  fi
  before=$(git -C "$REPO_ROOT" rev-parse HEAD)
  step "拉取 $upstream（git pull --ff-only）"
  run_logged git -C "$REPO_ROOT" pull --ff-only || rc=$?
  if [ "$rc" -ne 0 ]; then
    fail "git pull 失败（退出码 $rc）：本地有冲突的改动或分支已分叉，请手动处理"
    return "$rc"
  fi
  after=$(git -C "$REPO_ROOT" rev-parse HEAD)
  if [ "$after" = "$before" ]; then
    ok '代码已是最新，无需重新构建'
    return 0
  fi
  ok "已更新：${before:0:9}..${after:0:9}"
  run_logged git -C "$REPO_ROOT" log --oneline "$before..$after"
  step '重新构建'
  yu_BuildExe
}

# ── 调度与菜单 ────────────────────────────────────────

resolve_autostart_toggle() {
  service_state
  if [ "$SVC_AUTOSTART" = 1 ]; then echo AutostartOff; else echo AutostartOn; fi
}

yu_action() {
  log_line "--- $1 ($(action_title "$1")) ---"
  "yu_$1"
}

show_result() {
  if [ "$2" -eq 0 ]; then
    line "✓ $(action_title "$1")：完成" "$C_OK"
  else
    line "✗ $(action_title "$1")：失败（退出码 $2），日志 $LOG_PATH" "$C_ERR"
  fi
}

show_menu() {
  local url info choice key action rc built
  while true; do
    url=$(configured_url)
    built=""
    [ -f "$EXE" ] || built='（未构建）'
    echo
    echo "${C_STEP}===== MinIO Yu 快捷菜单 =====${C_END}"
    echo "${C_DIM}  运行目录  $HOME_DIR${C_END}"
    echo "${C_DIM}  程序      $EXE$built${C_END}"
    if info=$(instance_info "$url" 1); then
      echo "${C_OK}  状态      运行中（$(format_mode "$(json_field "$info" mode)")）$url${C_END}"
    else
      echo "${C_DIM}  状态      未运行（$url）${C_END}"
    fi
    echo "${C_HEAD}【环境】${C_END}"
    echo '  1) 环境自检（Go / Node / pnpm / Git / 端口占用 / 磁盘空间）'
    echo '  2) 安装或修复依赖（检查 Go 和 Node 并给出安装命令，安装 pnpm 和前端依赖）'
    echo "${C_HEAD}【构建】${C_END}"
    echo '  3) 构建前端      4) 构建程序（快速：只编本机平台，前端没改则跳过）'
    echo '  5) 打包发布（Windows + Linux + 校验和）'
    echo "${C_HEAD}【运行】${C_END}"
    echo '  6) 后台运行 / 停止（输出写入 <运行目录>/logs/run.out）   7) 开发模式（Vite 热更新 + 后端）'
    echo '  8) 打开控制台'
    echo "${C_HEAD}【服务】${C_END}"
    echo '  S) 系统服务（systemd，需要 sudo）：s 启动 / p 停止 / r 重启 / v 状态 / i 安装 / u 卸载 / a 开机自启开关'
    echo "${C_HEAD}【维护】${C_END}"
    echo '  9) 查看实时日志   10) 重置管理员密码   11) 备份配置'
    echo '  12) 更新代码（git pull 后重新构建）'
    echo '  0) 退出'
    read -r -p '请选择: ' choice || return 0
    choice=$(trim "$choice")
    [ "$choice" = 0 ] && return 0
    [ -n "$choice" ] || continue
    if [ "${choice,,}" = s ]; then
      service_state
      echo "${C_DIM}  系统服务：$(format_service_state)${C_END}"
      echo "${C_DIM}  s=启动  p=停止  r=重启  v=状态  i=安装  u=卸载  a=开机自启开关${C_END}"
      read -r -p '选择操作（直接回车返回）: ' key || return 0
      key=$(trim "$key")
      [ -n "$key" ] || continue
      action=$(resolve_service_action "$key")
    else
      action=$(resolve_menu_action "$choice")
    fi
    if [ -z "$action" ]; then
      fail "无效选择：$choice"
      continue
    fi
    [ "$action" = AutostartToggle ] && action=$(resolve_autostart_toggle)
    yu_action "$action"
    rc=$?
    show_result "$action" "$rc"
  done
}

usage() { sed -n '2,12p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; }

parse_args() {
  local opt
  while [ $# -gt 0 ]; do
    opt=${1,,}
    case $opt in
      --*=*)
        set -- "${1%%=*}" "${1#*=}" "${@:2}"
        continue
        ;;
      -h | -help | --help)
        usage
        exit 0
        ;;
      -run | --run | -homedir | -home | --home | --home-dir | -exe | --exe | -version | --version | -logfile | --log-file)
        if [ $# -lt 2 ]; then
          echo "[!] $1 需要一个值（--help 查看用法）" >&2
          exit 2
        fi
        case $opt in
          -run | --run) RUN_ACTION=$2 ;;
          -homedir | -home | --home | --home-dir) HOME_DIR=$2 ;;
          -exe | --exe) EXE=$2 ;;
          -version | --version) VERSION=$2 ;;
          *) LOG_FILE=$2 ;;
        esac
        shift 2
        ;;
      *)
        echo "[!] 未知参数：$1（--help 查看用法）" >&2
        exit 2
        ;;
    esac
  done
}

main() {
  parse_args "$@"
  HOME_DIR=$(abs_path "${HOME_DIR:-$REPO_ROOT/run}")
  EXE=$(abs_path "${EXE:-$REPO_ROOT/dist/local/minio-yu$EXE_EXT}")
  init_log
  if [ -f "$(config_file)" ] && [ ! -r "$(config_file)" ]; then
    warn "没有权限读取 $(config_file)，端口按默认值推断；需要时用 sudo 运行本脚本"
  fi
  if [ -n "$RUN_ACTION" ]; then
    local action rc
    if ! action=$(resolve_run_action "$RUN_ACTION"); then
      fail "未知动作：$RUN_ACTION"
      echo "可用动作：$(printf '%s, ' "${ACTIONS[@]}" | sed 's/, $//')"
      exit 2
    fi
    yu_action "$action"
    rc=$?
    [ "$rc" -eq 0 ] || line "✗ $(action_title "$action")：失败（退出码 $rc），日志 $LOG_PATH" "$C_ERR"
    exit "$rc"
  fi
  INTERACTIVE=1
  echo "${C_DIM}日志：$LOG_PATH${C_END}"
  show_menu
  exit 0
}

# 被 source 时只定义函数（供测试复用）
if [ "${BASH_SOURCE[0]}" = "$0" ]; then
  main "$@"
fi
