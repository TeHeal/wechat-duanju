#!/usr/bin/env bash
# 一键验证：AI 完成任何任务前都必须运行并全部通过。
# 用法：scripts/verify.sh
# 还没创建的部分（例如 server/go.mod、miniprogram/package.json 不存在）会自动跳过。
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

# Windows 上 Git Bash 可能找不到刚安装的 Node，补上默认安装路径
if ! command -v node >/dev/null 2>&1 && [ -d "/c/Program Files/nodejs" ]; then
  export PATH="/c/Program Files/nodejs:$PATH"
fi

MAX_LINES=600
failed=0
pass() { echo "  [通过] $1"; }
fail() { echo "  [失败] $1"; failed=1; }
skip() { echo "  [跳过] $1"; }

echo "== 仓库检查 =="

# 1. 不允许把密钥类文件纳入 git
leaked=$(git ls-files --cached --others --exclude-standard 2>/dev/null \
  | grep -E '(^|/)(config\.yaml|\.env|[^/]*\.pem|[^/]*\.key|[^/]*\.p12)$' || true)
if [ -n "$leaked" ]; then
  fail "发现可能含密钥的文件未被忽略：$leaked"
else
  pass "没有密钥类文件"
fi

# 2. 源文件行数上限（生成代码除外）
long_files=$(find server miniprogram/src -type f \( -name '*.go' -o -name '*.ts' \) \
  -not -path '*/gen/*' -not -path '*/node_modules/*' 2>/dev/null \
  | while read -r f; do n=$(wc -l < "$f"); [ "$n" -gt "$MAX_LINES" ] && echo "$f($n 行)"; done)
if [ -n "$long_files" ]; then
  fail "以下文件超过 $MAX_LINES 行，请拆分：$long_files"
else
  pass "源文件均不超过 $MAX_LINES 行"
fi

# 3. 各端说明文件存在
for f in AGENTS.md server/AGENTS.md miniprogram/AGENTS.md api/openapi.yaml; do
  [ -f "$f" ] && pass "存在 $f" || fail "缺少 $f"
done

echo "== 后端 server/ =="
if [ -f server/go.mod ]; then
  (
    cd server || exit 1
    unformatted=$(gofmt -l . | grep -v '/gen/' || true)
    if [ -n "$unformatted" ]; then echo "  [失败] 未格式化：$unformatted"; exit 1; fi
    echo "  [通过] gofmt"
    go mod tidy -diff >/dev/null && echo "  [通过] go.mod 已整理" || { echo "  [失败] go.mod 需要 go mod tidy"; exit 1; }
    gen=internal/gen/openapi/openapi.gen.go
    if [ -f "$gen" ]; then
      before=$(sha256sum "$gen")
      go generate ./internal/gen/openapi/... || exit 1
      if [ "$before" != "$(sha256sum "$gen")" ]; then
        echo "  [失败] 生成代码与 api/openapi.yaml 不一致，已重新生成，请检查改动后再验证"; exit 1
      fi
      echo "  [通过] Go 生成代码与契约一致"
    fi
    go vet ./... && echo "  [通过] go vet" || exit 1
    go test ./... && echo "  [通过] go test" || exit 1
  ) || failed=1
else
  skip "server/go.mod 不存在"
fi

echo "== 小程序 miniprogram/ =="
if [ -f miniprogram/package.json ]; then
  (
    cd miniprogram || exit 1
    [ -d node_modules ] || npm ci --no-audit --no-fund || exit 1
    gen=typings/api.gen.d.ts
    if grep -q '"gen:api"' package.json; then
      before=$(sha256sum "$gen" 2>/dev/null || true)
      npm run --silent gen:api >/dev/null || exit 1
      if [ "$before" != "$(sha256sum "$gen")" ]; then
        echo "  [失败] TS 类型与 api/openapi.yaml 不一致，已重新生成，请检查改动后再验证"; exit 1
      fi
      echo "  [通过] TS 类型与契约一致"
    fi
    for s in typecheck lint test; do
      if node -e "process.exit(require('./package.json').scripts?.['$s'] ? 0 : 1)"; then
        npm run --silent "$s" && echo "  [通过] npm run $s" || exit 1
      else
        echo "  [跳过] 没有 $s 脚本"
      fi
    done
  ) || failed=1
else
  skip "miniprogram/package.json 不存在"
fi

echo
if [ "$failed" -ne 0 ]; then
  echo "验证失败"
  exit 1
fi
echo "全部通过"
