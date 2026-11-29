#!/usr/bin/env bash
# yu.sh 的辅助函数测试：bash scripts/tests/yu.test.sh（Linux 或 Git Bash）
set -u

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
YU="$HERE/../yu.sh"
# shellcheck source=../yu.sh
. "$YU"

PASS=0
FAIL=0
assert_eq() { # assert_eq <名称> <期望> <实际>
  if [ "$2" = "$3" ]; then
    PASS=$((PASS + 1))
  else
    FAIL=$((FAIL + 1))
    printf '  [-] %s\n      期望: [%s]\n      实际: [%s]\n' "$1" "$2" "$3"
  fi
}

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

# ── env_value：与 minio-yu 的 config.env 规则一致 ──
printf '\xef\xbb\xbf# 注释\r\n\r\nMINIO_ROOT_USER=admin\r\n  YU_WEB_ADDRESS = 0.0.0.0:9251  \r\nexport MINIO_VOLUMES="/data dir"\r\nA='"'"'x y'"'"'\r\nB="unclosed\r\nNOEQUALS\r\n=novalue\r\nA=last' >"$TMP/config.env"
assert_eq 'env_value plain' admin "$(env_value "$TMP/config.env" MINIO_ROOT_USER)"
assert_eq 'env_value trims' 0.0.0.0:9251 "$(env_value "$TMP/config.env" YU_WEB_ADDRESS)"
assert_eq 'env_value export + quotes' '/data dir' "$(env_value "$TMP/config.env" MINIO_VOLUMES)"
assert_eq 'env_value last wins, no trailing newline' last "$(env_value "$TMP/config.env" A)"
assert_eq 'env_value unclosed quote kept' '"unclosed' "$(env_value "$TMP/config.env" B)"
assert_eq 'env_value missing key' '' "$(env_value "$TMP/config.env" NOEQUALS)"
env_value "$TMP/config.env" NOEQUALS >/dev/null
assert_eq 'env_value missing key status' 1 "$?"
assert_eq 'env_value missing file' '' "$(env_value "$TMP/missing.env" A)"

# ── local_url ──
while read -r addr want; do
  [ "$addr" = '-' ] && addr=''
  assert_eq "local_url '$addr'" "$want" "$(local_url "$addr")"
done <<'EOF'
0.0.0.0:9001 http://127.0.0.1:9001
:9251 http://127.0.0.1:9251
localhost:9100 http://127.0.0.1:9100
127.0.0.2:9100 http://127.0.0.1:9100
[::]:9001 http://127.0.0.1:9001
[::1]:9001 http://127.0.0.1:9001
192.168.1.5:9001 http://192.168.1.5:9001
[fe80::1]:9001 http://[fe80::1]:9001
- http://127.0.0.1:9001
garbage http://127.0.0.1:9001
EOF
assert_eq 'address_port' 9251 "$(address_port 0.0.0.0:9251 9001)"
assert_eq 'address_port default' 9001 "$(address_port garbage 9001)"

# ── version_ge ──
check_ge() { if version_ge "$1" "$2"; then echo yes; else echo no; fi; }
assert_eq 'version_ge newer' yes "$(check_ge 1.26.4 1.24)"
assert_eq 'version_ge equal' yes "$(check_ge 1.24 1.24)"
assert_eq 'version_ge older patch' no "$(check_ge 18.11.0 18.12)"
assert_eq 'version_ge major' yes "$(check_ge 20.1.0 18.12)"
assert_eq 'version_ge numeric not lexical' yes "$(check_ge 9.10.0 9.0.2)"
assert_eq 'version_ge garbage' no "$(check_ge abc 1.0)"

# ── json_field（ping 响应） ──
PING='{"app":"minio-yu","initialized":true,"minio":"running","mode":"foreground","switching":false,"version":"dev-1"}'
assert_eq 'json_field string' foreground "$(json_field "$PING" mode)"
assert_eq 'json_field bool' true "$(json_field "$PING" initialized)"
assert_eq 'json_field missing' '' "$(json_field "$PING" nope)"

# ── 动作与菜单 ──
assert_eq 'menu 1' CheckEnv "$(resolve_menu_action 1)"
assert_eq 'menu trims' Update "$(resolve_menu_action ' 12 ')"
assert_eq 'menu 13 is Windows only' '' "$(resolve_menu_action 13)"
assert_eq 'menu 0' '' "$(resolve_menu_action 0)"
assert_eq 'service s' ServiceStart "$(resolve_service_action s)"
assert_eq 'service A' AutostartToggle "$(resolve_service_action A)"
assert_eq 'run case-insensitive' BuildExe "$(resolve_run_action buildexe)"
assert_eq 'run unknown' '' "$(resolve_run_action Nope)"
missing=""
for a in "${ACTIONS[@]}"; do
  declare -F "yu_$a" >/dev/null || missing="$missing $a"
  [ -n "$(action_title "$a")" ] || missing="$missing title:$a"
done
assert_eq 'every action has a function and a title' '' "$missing"
for k in "${!MENU_KEYS[@]}"; do
  assert_eq "menu key $k is an action" yes "$(is_action "${MENU_KEYS[$k]}" && echo yes || echo no)"
done
assert_eq 'action count' 21 "${#ACTIONS[@]}"

# ── 入口 ──
out=$(bash "$YU" -Run Nope --log-file "$TMP/nope.log" 2>&1)
assert_eq 'unknown action exits 2' 2 "$?"
assert_eq 'unknown action lists actions' yes "$(grep -q 'CheckEnv' <<<"$out" && echo yes || echo no)"
mkdir -p "$TMP/home"
printf 'MINIO_ROOT_USER=admin\n' >"$TMP/home/config.env"
bash "$YU" --run backup --home "$TMP/home" --log-file "$TMP/yu.log" >/dev/null 2>&1
assert_eq 'Backup exit code' 0 "$?"
assert_eq 'Backup copies config' 1 "$(find "$TMP/home/backup" -name 'config-*.env' | wc -l | tr -d ' ')"
assert_eq 'log written' yes "$(grep -q '已备份到' "$TMP/yu.log" && echo yes || echo no)"
bash "$YU" -Run Backup -HomeDir "$TMP/nohome" -LogFile "$TMP/nohome.log" >/dev/null 2>&1
assert_eq 'Backup without config fails' 1 "$?"

echo "通过 $PASS 项，失败 $FAIL 项"
[ "$FAIL" -eq 0 ]
