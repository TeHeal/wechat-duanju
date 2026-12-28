#!/usr/bin/env bash
# 由 api/openapi.yaml 生成两端代码：
#   - Go：server/internal/gen/openapi/（oapi-codegen）
#   - TS：miniprogram/typings/api.gen.d.ts（openapi-typescript；放在代码包之外，只用 import type 引用）
# 用法：scripts/gen-api.sh
# 生成的文件不要手改；改接口请改 api/openapi.yaml 后重新运行本脚本。
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
SPEC="api/openapi.yaml"

if [ -f server/go.mod ] && [ -f server/internal/gen/openapi/oapi-codegen.yaml ]; then
  echo "生成 Go 接口代码……"
  (cd server && go generate ./internal/gen/openapi/...)
else
  echo "[跳过] 后端尚未配置 oapi-codegen（需要 server/go.mod 和 server/internal/gen/openapi/oapi-codegen.yaml）"
fi

if [ -f miniprogram/package.json ] && grep -q '"gen:api"' miniprogram/package.json; then
  echo "生成小程序 TS 类型……"
  (cd miniprogram && npm run --silent gen:api)
else
  echo "[跳过] 小程序尚未配置 gen:api 脚本"
fi

echo "完成。规格文件：$SPEC"
