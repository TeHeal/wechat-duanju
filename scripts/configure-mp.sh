#!/usr/bin/env bash
# 小程序端一键配置脚本：交互修改 AppID、线上后端域名、小程序名称与运营主体。
# 用法：bash scripts/configure-mp.sh
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
if ! command -v node >/dev/null 2>&1 && [ -d "/c/Program Files/nodejs" ]; then
  export PATH="/c/Program Files/nodejs:$PATH"
fi
command -v node >/dev/null 2>&1 || { echo "找不到 node，请先安装 Node.js LTS"; exit 1; }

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
echo "  wechat-duanju 小程序端一键配置"
echo "=================================================="
echo

APP_ID=$(ask "1) 微信小程序 AppID（测试预览留空则保持 touristappid）" "touristappid")
DOMAIN_RAW=$(ask "2) 线上后端域名（例如 https://api.example.com，无需带 /api/v1）" "https://api.example.com")
APP_NAME=$(ask "3) 小程序名称（用于协议、隐私政策与关于页）" "示例短剧小程序")
OPERATOR=$(ask "4) 运营主体全称（须与微信公众平台备案主体一致）" "示例运营主体")

export MP_ROOT="$ROOT/miniprogram"
export MP_APP_ID="$APP_ID"
export MP_DOMAIN="$DOMAIN_RAW"
export MP_APP_NAME="$APP_NAME"
export MP_OPERATOR="$OPERATOR"

node - <<'NODE'
const fs = require('node:fs')
const path = require('node:path')

const root = process.env.MP_ROOT
const appId = process.env.MP_APP_ID.trim()
const rawDomain = process.env.MP_DOMAIN.trim().replace(/\/+$/, '')
const baseDomain = /^https?:\/\//i.test(rawDomain) ? rawDomain : `https://${rawDomain}`
const apiBase = baseDomain.endsWith('/api/v1') ? baseDomain : `${baseDomain}/api/v1`
const appName = process.env.MP_APP_NAME.trim()
const operator = process.env.MP_OPERATOR.trim()
const today = new Date().toISOString().slice(0, 10)

// 1. project.config.json
const cfgPath = path.join(root, 'project.config.json')
const cfg = JSON.parse(fs.readFileSync(cfgPath, 'utf8'))
cfg.appid = appId
fs.writeFileSync(cfgPath, JSON.stringify(cfg, null, 2) + '\n', 'utf8')

// 2. src/config/env.ts
const envPath = path.join(root, 'src/config/env.ts')
let envSrc = fs.readFileSync(envPath, 'utf8')
envSrc = envSrc
  .replace(/trial:\s*'[^']*'/, `trial: '${apiBase}'`)
  .replace(/release:\s*'[^']*'/, `release: '${apiBase}'`)
fs.writeFileSync(envPath, envSrc, 'utf8')

// 3. src/config/app-info.ts
const infoPath = path.join(root, 'src/config/app-info.ts')
const esc = (s) => s.replace(/\\/g, '\\\\').replace(/'/g, "\\'")
const infoSrc = `// 小程序与运营方信息：协议、隐私政策、关于页使用。
// 开源使用者：换成自己的小程序名称和运营主体（与公众平台登记的主体一致）。
export const APP_INFO = {
  name: '${esc(appName)}',
  operator: '${esc(operator)}',
  /** 协议和隐私政策的生效日期 */
  effectiveDate: '${today}',
} as const
`
fs.writeFileSync(infoPath, infoSrc, 'utf8')

console.log('已更新：')
console.log('  - miniprogram/project.config.json (appid =', appId, ')')
console.log('  - miniprogram/src/config/env.ts (trial/release =', apiBase, ')')
console.log('  - miniprogram/src/config/app-info.ts (name =', appName, ', operator =', operator, ')')
NODE

echo
echo "下一步："
echo "  1. 在微信公众平台将 ${DOMAIN_RAW} 加入 request 与 downloadFile 合法域名"
echo "  2. 用微信开发者工具导入 miniprogram/ 目录，编译测试后点击「上传」"
echo "  3. 提审前建议运行：bash scripts/release-check.sh"
