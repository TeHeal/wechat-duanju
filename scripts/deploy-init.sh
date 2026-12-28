#!/usr/bin/env bash
# 生产部署一键初始化脚本：自动检测服务器内存、生成随机密钥、配置 deploy/.env 与文件目录权限。
# 用法：bash scripts/deploy-init.sh
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DEPLOY_DIR="$ROOT/deploy"
ENV_FILE="$DEPLOY_DIR/.env"

rand_hex() {
  local bytes="$1"
  if command -v openssl >/dev/null 2>&1; then
    openssl rand -hex "$bytes"
  elif command -v python3 >/dev/null 2>&1; then
    python3 -c "import secrets; print(secrets.token_hex($bytes))"
  elif command -v node >/dev/null 2>&1; then
    node -e "console.log(require('crypto').randomBytes($bytes).toString('hex'))"
  else
    LC_ALL=C tr -dc 'a-f0-9' </dev/urandom | head -c "$((bytes * 2))"
  fi
}

ask() {
  local prompt="$1" default="${2:-}" val=""
  if [ -n "$default" ]; then
    read -r -p "$prompt [$default]: " val
    echo "${val:-$default}"
  else
    read -r -p "$prompt: " val
    echo "$val"
  fi
}

echo "=================================================="
echo "  wechat-duanju 生产部署一键初始化"
echo "=================================================="
echo

if ! command -v docker >/dev/null 2>&1; then
  echo "警告：未检测到 docker，请先安装 Docker 与 Docker Compose 插件后再启动服务。"
fi

# 探测内存以给出默认档位
MEM_MB=4096
if [ -r /proc/meminfo ]; then
  MEM_MB=$(awk '/MemTotal:/ {printf "%d", $2/1024}' /proc/meminfo)
  echo "检测到本机内存：约 ${MEM_MB} MB"
fi
DEFAULT_PROFILE="4g"
if [ "$MEM_MB" -lt 3200 ]; then
  DEFAULT_PROFILE="2g"
  echo "提示：内存小于 3.2G，默认推荐 2G 轻量参数（并建议配置至少 2G swap）。"
fi

echo
DOMAIN=$(ask "1) 后端已备案域名（不带 https://，例如 api.example.com）" "api.example.com")
WECHAT_APP_ID=$(ask "2) 微信小程序 AppID（例如 wx1234567890abcdef）" "")
WECHAT_APP_SECRET=$(ask "3) 微信小程序 AppSecret（只写入本地 .env，绝不提交）" "")

echo
echo "4) 运行模式："
echo "   1) debug   — 体验测试模式（未开通虚拟支付前使用，支付走开发桩直接到账）"
echo "   2) release — 正式上线模式（需填写现网虚拟支付 offerId 与 AppKey）"
MODE_CHOICE=$(ask "请选择 [1/2]" "1")
APP_MODE="debug"
PAY_OFFER_ID=""
PAY_APP_KEY=""
PAY_ENV="1"
if [ "$MODE_CHOICE" = "2" ]; then
  APP_MODE="release"
  PAY_ENV="0"
  PAY_OFFER_ID=$(ask "   虚拟支付 offerId" "")
  PAY_APP_KEY=$(ask "   虚拟支付现网 AppKey" "")
fi
PAY_COIN_RATIO=$(ask "5) 泡泡兑换比例（1 元 = 多少泡泡，须与公众平台代币配置一致）" "100")

echo
echo "6) 反向代理方式："
echo "   1) 内置 Caddy 自动申请 HTTPS（裸机推荐，需开放 80/443 端口）"
echo "   2) 已有宝塔 / 1Panel / Nginx（不启动 Caddy，仅暴露 127.0.0.1:8088）"
PROXY_CHOICE=$(ask "请选择 [1/2]" "1")
SERVER_PORT="8088"
if [ "$PROXY_CHOICE" = "2" ]; then
  SERVER_PORT=$(ask "   宿主机本机映射端口（127.0.0.1:<端口>）" "8088")
fi

echo
echo "7) 内存档位："
echo "   2g — 2 核 2G 轻量服务器（Dgraph 1G / 缓存 64MB / Redis 64MB）"
echo "   4g — 2 核 4G 及以上标准服务器（Dgraph 4G / 缓存 1024MB / Redis 256MB）"
MEM_PROFILE=$(ask "请选择 [2g/4g]" "$DEFAULT_PROFILE")
if [ "$MEM_PROFILE" = "2g" ]; then
  DGRAPH_MEMORY="1G"
  DGRAPH_GOMEMLIMIT="600MiB"
  DGRAPH_CACHE_MB="64"
  ZERO_MEMORY="256M"
  REDIS_MAXMEMORY="64mb"
else
  DGRAPH_MEMORY="4G"
  DGRAPH_GOMEMLIMIT="2GiB"
  DGRAPH_CACHE_MB="1024"
  ZERO_MEMORY="1G"
  REDIS_MAXMEMORY="256mb"
fi

echo
echo "8) 后端镜像来源："
echo "   1) 本地源码编译（自动开启国内 GOPROXY / 阿里云 APK 镜像加速）"
echo "   2) 直接拉取 GHCR 预构建镜像（ghcr.io/teheal/wechat-duanju-server:latest，省内存）"
IMG_CHOICE=$(ask "请选择 [1/2]" "1")
SERVER_IMAGE="duanju-server:local"
GOPROXY="https://goproxy.cn,direct"
APK_MIRROR="mirrors.aliyun.com"
if [ "$IMG_CHOICE" = "2" ]; then
  SERVER_IMAGE="ghcr.io/teheal/wechat-duanju-server:latest"
fi

JWT_SECRET=$(rand_hex 32)
REDIS_PASSWORD=$(rand_hex 16)
VERSION=$(git -C "$ROOT" rev-parse --short HEAD 2>/dev/null || echo "v0.1.0")

if [ -f "$ENV_FILE" ]; then
  BACKUP="${ENV_FILE}.bak.$(date +%Y%m%d%H%M%S)"
  cp "$ENV_FILE" "$BACKUP"
  echo "已备份原有 .env 到：$BACKUP"
fi

cat > "$ENV_FILE" <<EOF
# 由 scripts/deploy-init.sh 自动生成（已在 .gitignore 中，绝不提交）
DOMAIN=${DOMAIN}
APP_MODE=${APP_MODE}
VERSION=${VERSION}
SERVER_IMAGE=${SERVER_IMAGE}
SERVER_PORT=${SERVER_PORT}
GOPROXY=${GOPROXY}
APK_MIRROR=${APK_MIRROR}

JWT_SECRET=${JWT_SECRET}
REDIS_PASSWORD=${REDIS_PASSWORD}

WECHAT_APP_ID=${WECHAT_APP_ID}
WECHAT_APP_SECRET=${WECHAT_APP_SECRET}
WECHAT_LOCK_KEY=string

PAY_OFFER_ID=${PAY_OFFER_ID}
PAY_APP_KEY=${PAY_APP_KEY}
PAY_COIN_RATIO=${PAY_COIN_RATIO}
PAY_ENV=${PAY_ENV}

DGRAPH_MEMORY=${DGRAPH_MEMORY}
DGRAPH_GOMEMLIMIT=${DGRAPH_GOMEMLIMIT}
DGRAPH_CACHE_MB=${DGRAPH_CACHE_MB}
ZERO_MEMORY=${ZERO_MEMORY}
REDIS_MAXMEMORY=${REDIS_MAXMEMORY}
EOF
chmod 600 "$ENV_FILE"

mkdir -p "$DEPLOY_DIR/data/prod/files"
if [ "$(id -u 2>/dev/null || echo 1)" = "0" ]; then
  chown -R 10001:10001 "$DEPLOY_DIR/data/prod/files"
  echo "已设置 deploy/data/prod/files 目录属主为 uid 10001。"
else
  echo "提示：若在 Linux 服务器上运行，请执行：sudo chown -R 10001:10001 deploy/data/prod/files"
fi

COMPOSE_FILES="-f docker-compose.prod.yml"
if [ "$PROXY_CHOICE" = "2" ]; then
  COMPOSE_FILES="$COMPOSE_FILES -f docker-compose.no-caddy.yml"
fi
UP_FLAGS="-d --build"
if [ "$IMG_CHOICE" = "2" ]; then
  UP_FLAGS="-d --pull always --no-build"
fi

echo
echo "=================================================="
echo "  初始化完成！配置文件已写入：deploy/.env"
echo "=================================================="
echo "启动服务："
echo "  cd deploy && docker compose ${COMPOSE_FILES} --env-file .env up ${UP_FLAGS}"
echo
if [ "$PROXY_CHOICE" = "2" ]; then
  echo "反代提醒：请参考 deploy/nginx-proxy.example.conf，在宝塔 / 1Panel / Nginx 中"
  echo "将 https://${DOMAIN} 反向代理到 http://127.0.0.1:${SERVER_PORT}"
  echo
fi
echo "健康检查："
echo "  curl -fs https://${DOMAIN}/api/v1/healthz"
echo
echo "下一步（小程序端）："
echo "  bash scripts/configure-mp.sh"
