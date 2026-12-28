#!/usr/bin/env bash
# 生成推荐页示例片段：为 server/seed/dramas.json 里每部剧生成一个 8 秒竖屏短视频（渐变底 + 剧名字幕）。
# 只用于本地调试和截图，正式剧集来自微信媒资管理。
# 用法：scripts/gen-sample-media.sh [输出目录，默认 server/data/files]
# 依赖：ffmpeg（Windows：winget install Gyan.FFmpeg）、node；中文字体默认用 C:/Windows/Fonts/msyhbd.ttc，可用 FONT 环境变量覆盖。
# 生成后重启后端（内存模式）或重新运行 go run ./cmd/seed，推荐页就会带上视频。
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT="${1:-$ROOT/server/data/files}"
FONT="${FONT:-C:/Windows/Fonts/msyhbd.ttc}"

if ! command -v node >/dev/null 2>&1 && [ -d "/c/Program Files/nodejs" ]; then
  export PATH="/c/Program Files/nodejs:$PATH"
fi
if ! command -v ffmpeg >/dev/null 2>&1; then
  for d in /c/Users/*/AppData/Local/Microsoft/WinGet/Packages/Gyan.FFmpeg*/ffmpeg-*/bin; do
    [ -x "$d/ffmpeg" ] && export PATH="$PATH:$d" && break
  done
fi
command -v ffmpeg >/dev/null || { echo "找不到 ffmpeg"; exit 1; }

mkdir -p "$OUT/samples"
OUT="$(cd "$OUT" && pwd)"
# ffmpeg 滤镜参数里盘符的冒号难以转义：把字体复制到临时目录，用相对路径引用
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
cp "$FONT" "$WORK/font.ttc"
cd "$WORK"
COLORS=("0xFF5F8F 0x6A3DE8" "0xFF9A44 0xFC3D6E" "0x21D4FD 0x3A47D5" "0x2AF598 0x08AEEA" "0xF7B733 0xE2435B" "0xFFB199 0x8E44AD")

i=0
node -e '
  const items = JSON.parse(require("fs").readFileSync(process.argv[1], "utf8"));
  for (const d of items) console.log(d.id + "\t" + d.title.split(/[，,：:]/)[0]);
' "$ROOT/server/seed/dramas.json" | tr -d '\r' | while IFS=$'\t' read -r id title; do
  read -r c0 c1 <<<"${COLORS[$((i % ${#COLORS[@]}))]}"
  i=$((i + 1))
  dst="$OUT/samples/$id.mp4"
  echo "生成 $dst（$title）"
  ffmpeg -nostdin -y -loglevel error \
    -f lavfi -i "gradients=s=720x1280:c0=$c0:c1=$c1:x0=0:y0=0:x1=720:y1=1280:speed=0.015:d=8:r=24" \
    -vf "\
drawtext=fontfile=font.ttc:text='$title':fontsize=64:fontcolor=white:x=(w-text_w)/2:y=h*0.36:shadowcolor=black@0.35:shadowx=2:shadowy=3,\
drawtext=fontfile=font.ttc:text='第 1 集 · 示例片段':fontsize=34:fontcolor=white@0.85:x=(w-text_w)/2:y=h*0.36+100,\
drawtext=fontfile=font.ttc:text='%{eif\:t+1\:d}s':fontsize=28:fontcolor=white@0.6:x=w-text_w-40:y=60" \
    -c:v libx264 -preset veryfast -crf 30 -pix_fmt yuv420p -movflags +faststart -an "$dst"
done
echo "完成：$(ls "$OUT/samples" | wc -l) 个片段"
