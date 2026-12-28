#!/usr/bin/env bash
# 上线前自检：上传体验版 / 提交审核前运行，逐项列出还没做好的事。
# 用法：scripts/release-check.sh
# 只检查仓库里能看到的内容和线上后端是否可达；公众平台上的设置（类目、隐私指引、虚拟支付、合法域名）
# 无法用脚本检查，见 docs/runbooks/release-checklist.md 逐项人工确认。
# 有任何一项不通过时退出码为 1。
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MP="$ROOT/miniprogram"
SRC="$MP/src"
fail=0
pass() { echo "  [通过] $1"; }
todo() { echo "  [待办] $1"; fail=1; }

echo "== 小程序 =="
env_url() { grep -oE "^\s*$1: *'[^']*'" "$SRC/config/env.ts" | sed -E "s/.*'([^']*)'/\1/"; }
for env in trial release; do
  url="$(env_url "$env")"
  if [ -z "$url" ]; then
    todo "env.ts 里找不到 $env 地址"
  elif [[ "$url" != https://* ]] || [[ "$url" == *example.com* ]]; then
    todo "env.ts 的 $env 地址还是占位或不是 https：$url"
  else
    pass "env.ts 的 $env 地址：$url"
  fi
done

if grep -q "DEV_API_OVERRIDE = ''" "$SRC/config/dev-override.ts"; then
  pass "dev-override.ts 为空（没有残留的预览地址）"
else
  todo "dev-override.ts 不为空：用 git checkout 还原后再上传"
fi

appid="$(grep -oE '"appid": *"[^"]*"' "$MP/project.config.json" | sed -E 's/.*"([^"]*)"$/\1/')"
if [[ "$appid" =~ ^wx[0-9a-f]{16}$ ]]; then pass "project.config.json appid：$appid"; else todo "project.config.json 的 appid 不对：$appid"; fi
if grep -qE '"urlCheck": *true' "$MP/project.config.json"; then pass "project.config.json 开启了合法域名校验"; else todo "project.config.json 的 urlCheck 应为 true"; fi

if grep -q "operator: '[^']\+'" "$SRC/config/app-info.ts" && grep -q "effectiveDate: '[0-9-]\+'" "$SRC/config/app-info.ts"; then
  pass "app-info.ts 填写了运营主体和协议生效日期"
else
  todo "app-info.ts 的运营主体或生效日期没填"
fi

echo "== 线上后端 =="
for env in trial release; do
  url="$(env_url "$env")"
  [[ "$url" == https://* && "$url" != *example.com* ]] || { todo "$env 后端地址未设置，跳过连通检查"; continue; }
  if curl -fsS -m 5 "$url/healthz" >/dev/null 2>&1; then pass "$env 后端可访问：$url/healthz"; else todo "$env 后端访问不到：$url/healthz"; fi
done

echo
if [ "$fail" = 0 ]; then
  echo "自检通过。再按 docs/runbooks/release-checklist.md 确认公众平台上的事项。"
else
  echo "还有待办项。公众平台上的事项见 docs/runbooks/release-checklist.md。"
fi
exit "$fail"
