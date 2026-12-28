// 由 icons/*.svg 生成 src/components/base/ui-icon/icons.gen.scss（不要手改生成文件）。
// 图标用 CSS 遮罩显示，颜色跟随文字颜色（currentColor），所以 SVG 里只用黑色。
// 用法：npm run gen:icons；加 --check 只检查生成文件是否最新（verify 用）。
import { readdirSync, readFileSync, writeFileSync, existsSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const srcDir = join(root, 'icons')
const out = join(root, 'src/components/base/ui-icon/icons.gen.scss')

const names = readdirSync(srcDir).filter((f) => f.endsWith('.svg')).sort()
let scss = '// 由 scripts/gen-icons.mjs 根据 icons/*.svg 生成，不要手改。\n'
for (const f of names) {
  const svg = readFileSync(join(srcDir, f), 'utf8').trim()
  const b64 = Buffer.from(svg).toString('base64')
  const url = `url("data:image/svg+xml;base64,${b64}")`
  scss += `.ui-icon--${f.replace(/\.svg$/, '')} {\n  -webkit-mask-image: ${url};\n  mask-image: ${url};\n}\n`
}

if (process.argv.includes('--check')) {
  const cur = existsSync(out) ? readFileSync(out, 'utf8') : ''
  if (cur !== scss) {
    console.error('icons.gen.scss 不是最新的，请运行 npm run gen:icons')
    process.exit(1)
  }
  console.log(`图标生成文件是最新的（${names.length} 个）`)
} else {
  writeFileSync(out, scss)
  console.log(`已生成 ${names.length} 个图标 → ${out}`)
}
