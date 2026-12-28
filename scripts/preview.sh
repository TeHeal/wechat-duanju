#!/usr/bin/env bash
# 生成真机预览二维码：开发版在手机上访问本机后端（局域网地址）。
# 用法：scripts/preview.sh            自动找本机局域网 IPv4
#       LAN_IP=192.168.1.8 scripts/preview.sh   手动指定
# 前提：
#   1. 开发者工具已登录，并在「设置 → 安全设置」打开服务端口；
#   2. 后端监听所有网卡（默认 :8088），并用局域网地址作为对外地址启动，否则手机上封面和示例视频加载不出来：
#        cd server && APP_APP_PUBLIC_URL=http://<局域网IP>:8088 go run ./cmd/server
#   3. 手机与电脑在同一局域网，Windows 防火墙放行 8088 入站；
#   4. 手机打开小程序后，右上角「…」→「开发调试」→ 打开调试（开发版用 http 和 IP 地址必须开调试，否则请求被拦截）。
# 二维码图片写到 miniprogram/e2e/screenshots/preview-qr.png（不提交），终端里也会打印一份。
# 脚本运行期间会临时改写 miniprogram/src/config/dev-override.ts，结束时（包括出错、Ctrl+C）自动还原。
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MP="$ROOT/miniprogram"
OVERRIDE="$MP/src/config/dev-override.ts"
PORT="${API_PORT:-8088}"
OUT="$MP/e2e/screenshots"

detect_ip() {
  if command -v powershell >/dev/null 2>&1; then
    # 取有网关的那块网卡（真正连着局域网的），排除虚拟网卡和自动私有地址
    powershell -NoProfile -Command "(Get-NetIPConfiguration | Where-Object { \$_.IPv4DefaultGateway -ne \$null -and \$_.NetAdapter.Status -eq 'Up' } | Select-Object -First 1).IPv4Address.IPAddress" 2>/dev/null | tr -d '\r'
  elif command -v ipconfig >/dev/null 2>&1 && ipconfig getifaddr en0 >/dev/null 2>&1; then
    ipconfig getifaddr en0
  else
    hostname -I 2>/dev/null | awk '{print $1}'
  fi
}

IP="${LAN_IP:-$(detect_ip)}"
[[ "$IP" =~ ^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "找不到局域网 IPv4，请用 LAN_IP=x.x.x.x 指定"; exit 1; }
API="http://$IP:$PORT/api/v1"

if curl -fsS -m 3 "$API/healthz" >/dev/null 2>&1; then
  echo "后端可访问：$API"
else
  echo "警告：$API/healthz 访问不到，确认后端已启动并监听所有网卡（app.addr=:$PORT）"
fi

# 找正在运行的开发者工具的服务端口：可能有多个用户目录，各自记录端口，命令行只认其中一个，所以直接探测
find_ide_port() {
  [ -n "${WECHAT_IDE_PORT:-}" ] && { echo "$WECHAT_IDE_PORT"; return; }
  local base f p
  base="$(cygpath -u "${LOCALAPPDATA:-}" 2>/dev/null || echo "${LOCALAPPDATA:-}")/微信开发者工具/User Data"
  for f in "$base"/*/Default/.ide; do
    [ -f "$f" ] || continue
    p="$(tr -d '\r\n ' < "$f")"
    curl -s -m 2 -o /dev/null "http://127.0.0.1:$p/" && { echo "$p"; return; }
  done
}
IDE_PORT="$(find_ide_port)"
[ -n "$IDE_PORT" ] || { echo "找不到开发者工具服务端口：确认已登录并在「设置 → 安全设置」打开服务端口，或用 WECHAT_IDE_PORT 指定"; exit 1; }

backup="$(mktemp)"
cp "$OVERRIDE" "$backup"
restore() { cp "$backup" "$OVERRIDE"; rm -f "$backup"; }
trap restore EXIT
sed -i "s#DEV_API_OVERRIDE = ''#DEV_API_OVERRIDE = '$API'#" "$OVERRIDE"
grep -q "$API" "$OVERRIDE" || { echo "改写 dev-override.ts 失败"; exit 1; }

mkdir -p "$OUT"
QR="$OUT/preview-qr.png"
INFO="$OUT/preview-info.json"
echo "生成预览（开发版后端：$API）……"
winpath() { cygpath -w "$1" 2>/dev/null || echo "$1"; }
rm -f "$QR" "$INFO"
# 开发者工具 HTTP 接口：/v2/preview
resp="$(curl -sS -m 180 --get "http://127.0.0.1:$IDE_PORT/v2/preview" \
  --data-urlencode "project=$(winpath "$MP")" \
  --data-urlencode "qr-format=image" \
  --data-urlencode "qr-output=$(winpath "$QR")" \
  --data-urlencode "info-output=$(winpath "$INFO")" 2>&1 | tr -d '\000' | head -c 300 || true)"
[ -s "$QR" ] || { echo "没有生成二维码，开发者工具返回：$resp"; exit 1; }
echo "二维码：$QR（用微信扫码）"
total="$(grep -o '"total": *[0-9]*' "$INFO" 2>/dev/null | head -1 | grep -o '[0-9]*$' || true)"
[ -n "$total" ] && echo "代码包总大小：$((total / 1024)) KB"
