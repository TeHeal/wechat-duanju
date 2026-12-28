// 结构守卫：把规格里的规则变成测试，违反即失败。
import { execFileSync } from 'node:child_process'
import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs'
import { join, relative } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import { palette } from '../src/styles/palette'

const root = fileURLToPath(new URL('..', import.meta.url))
const src = join(root, 'src')

function walk(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const p = join(dir, name)
    return statSync(p).isDirectory() ? walk(p) : [p]
  })
}
const files = walk(src).map((p) => relative(src, p).replace(/\\/g, '/'))
const read = (rel: string) => readFileSync(join(src, rel), 'utf8')

describe('结构守卫', () => {
  it('真机预览的后端地址覆盖在仓库里保持为空（只由 scripts/preview.sh 临时写入）', () => {
    expect(read('config/dev-override.ts')).toMatch(/DEV_API_OVERRIDE = ''/)
  })

  it('主包源码不超过 1.5MB（主包上限 2MB，给编译产物留余量；分包 packages/ 不计）', () => {
    const bytes = files.filter((f) => !f.startsWith('packages/')).reduce((n, f) => n + statSync(join(src, f)).size, 0)
    expect(bytes / 1024 / 1024).toBeLessThan(1.5)
  })

  it('样式和模板里不写死颜色（只能在 styles/tokens.scss 定义）', () => {
    const bad: string[] = []
    for (const f of files) {
      if (!/\.(scss|wxml)$/.test(f) || f === 'styles/tokens.scss' || f.endsWith('.gen.scss')) continue
      read(f).split('\n').forEach((line, i) => {
        const code = line.replace(/\/\/.*$/, '')
        if (/#[0-9a-fA-F]{3,8}\b|rgba?\(|hsla?\(/.test(code)) bad.push(`${f}:${i + 1}  ${line.trim()}`)
      })
    }
    expect(bad, `请改用 var(--xxx)：\n${bad.join('\n')}`).toEqual([])
  })

  it('palette.ts 与 tokens.scss 一致', () => {
    const tokens = read('styles/tokens.scss')
    const map: Record<keyof typeof palette, string> = {
      primary: '--color-primary', danger: '--color-danger', bg: '--color-bg', surface: '--color-surface',
      text1: '--color-text-1', text3: '--color-text-3', immersiveBg: '--immersive-bg',
    }
    for (const [k, v] of Object.entries(map)) {
      const m = tokens.match(new RegExp(`${v}:\\s*(#[0-9a-fA-F]+);`))
      expect(m?.[1]?.toLowerCase(), v).toBe(palette[k as keyof typeof palette])
    }
  })

  it('app.json 的原生颜色与设计变量一致', () => {
    const app = JSON.parse(read('app.json'))
    expect(app.tabBar.selectedColor).toBe(palette.primary)
    expect(app.window.backgroundColor).toBe(palette.bg)
  })

  it('每个页面和组件目录都有 index.ts / wxml / scss / json 四个文件', () => {
    const dirs = new Set(files.filter((f) => /(^|\/)index\.(ts|wxml|scss|json)$/.test(f) && f.includes('/')).map((f) => f.replace(/\/index\.\w+$/, '')))
    const missing: string[] = []
    for (const d of dirs) {
      for (const ext of ['ts', 'wxml', 'scss', 'json']) if (!existsSync(join(src, d, `index.${ext}`))) missing.push(`${d}/index.${ext}`)
    }
    expect(missing).toEqual([])
  })

  it('app.json 注册的页面都存在，主包只放 4 个 Tab 页', () => {
    const app = JSON.parse(read('app.json'))
    expect(app.pages).toHaveLength(4)
    const pages: string[] = [...app.pages, ...app.subPackages.flatMap((s: { root: string; pages: string[] }) => s.pages.map((p) => `${s.root}/${p}`))]
    for (const p of pages) expect(existsSync(join(src, `${p}.ts`)), p).toBe(true)
  })

  it('基础组件不引用业务组件（usingComponents）', () => {
    const bad = files
      .filter((f) => f.startsWith('components/base/') && f.endsWith('.json'))
      .filter((f) => /components\/biz|\/pages\/|\/packages\//.test(read(f)))
    expect(bad).toEqual([])
  })

  it('全局 usingComponents 的路径都存在', () => {
    const app = JSON.parse(read('app.json'))
    for (const p of Object.values(app.usingComponents) as string[]) {
      expect(existsSync(join(src, `${p}.ts`)), p).toBe(true)
    }
  })

  it('图标生成文件是最新的', () => {
    expect(() => execFileSync(process.execPath, [join(root, 'scripts/gen-icons.mjs'), '--check'], { stdio: 'pipe' })).not.toThrow()
  })

  it('源文件超过 400 行给出提醒，超过 600 行失败', () => {
    const lines = files.filter((f) => /\.(ts|wxml|scss)$/.test(f) && !f.includes('.gen.')).map((f) => [f, read(f).split('\n').length] as const)
    for (const [f, n] of lines) if (n > 400) console.warn(`提醒：${f} 有 ${n} 行，考虑拆分`)
    expect(lines.filter(([, n]) => n > 600)).toEqual([])
  })
})
