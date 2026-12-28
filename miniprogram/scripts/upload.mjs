// 上传代码为开发版本，之后在公众平台「管理 → 版本管理」里设为体验版或提交审核。
// 用法（在 miniprogram/ 下）：npm run upload -- "本次说明"
// 两种方式，自动选择：
//   1. 设置了 MP_UPLOAD_KEY（代码上传密钥文件路径）：用 miniprogram-ci 直接上传，不需要开发者工具；
//      公众平台开启了上传 IP 白名单时，要把本机出口 IP 加进去。密钥只放本地，绝不提交。
//   2. 没设置：通过正在运行的开发者工具上传（需已登录，并在「设置 → 安全设置」打开服务端口）。
// 版本号取 package.json 的 version。说明用 Node 发送（UTF-8），避免 Windows 命令行把中文转成 GBK 变成乱码。
import { readFileSync, existsSync, readdirSync, mkdirSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath, URL } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')

const override = readFileSync(join(root, 'src/config/dev-override.ts'), 'utf8')
if (!override.includes("DEV_API_OVERRIDE = ''")) {
  console.error('dev-override.ts 里有残留的预览地址，先清空再上传')
  process.exit(1)
}

const { version } = JSON.parse(readFileSync(join(root, 'package.json'), 'utf8'))
const desc = process.argv[2] || `v${version}`
console.log(`上传 v${version}：${desc}`)

const keyPath = process.env.MP_UPLOAD_KEY
const total = keyPath ? await uploadWithKey(keyPath) : await uploadWithIDE()
console.log(`上传成功${total ? `，代码包总大小 ${Math.round(total / 1024)} KB` : ''}`)
console.log('下一步：公众平台「管理 → 版本管理」里把这个开发版本设为体验版')

async function uploadWithKey(path) {
  if (!existsSync(path)) fail(`找不到密钥文件：${path}`)
  const { default: ci } = await import('miniprogram-ci')
  const projectConfig = JSON.parse(readFileSync(join(root, 'project.config.json'), 'utf8'))
  const project = new ci.Project({
    appid: projectConfig.appid,
    type: 'miniProgram',
    projectPath: root,
    privateKeyPath: path,
    ignores: ['node_modules/**/*', 'tests/**/*', 'e2e/**/*', 'scripts/**/*', 'icons/**/*'],
  })
  const r = await ci.upload({ project, version, desc, robot: 1, setting: { useProjectConfig: true }, onProgressUpdate: () => {} })
  return r?.subPackageInfo?.find((p) => p.name === '__FULL__')?.size
}

async function uploadWithIDE() {
  const port = await findIDEPort()
  if (!port) fail('找不到开发者工具服务端口：确认开发者工具已登录，并在「设置 → 安全设置」打开服务端口；或设置 MP_UPLOAD_KEY 用密钥上传')
  const out = join(root, 'e2e/screenshots')
  mkdirSync(out, { recursive: true })
  const q = new URLSearchParams({ project: root, version, desc, 'info-output': join(out, 'upload-info.json') })
  let url = `http://127.0.0.1:${port}/v2/upload?${q}`
  // 开发者工具先 303 到任务结果地址，任务没完成时会继续 303，手动跟随
  for (let i = 0; i < 120; i++) {
    const res = await fetch(url, { redirect: 'manual' })
    const loc = res.headers.get('location')
    if (res.status >= 300 && res.status < 400 && loc) {
      url = new URL(loc, `http://127.0.0.1:${port}`).toString()
      await new Promise((r) => setTimeout(r, 2000))
      continue
    }
    const text = (await res.text()).replace(/\0/g, '')
    let body
    try {
      body = JSON.parse(text)
    } catch {
      fail(`开发者工具返回：${text.slice(0, 300)}`)
    }
    if (res.status !== 200 || body.success === false || body.code) fail(`上传失败：${text.slice(0, 300)}`)
    return body?.info?.size?.total
  }
  fail('等待上传结果超时')
}

async function findIDEPort() {
  if (process.env.WECHAT_IDE_PORT) return process.env.WECHAT_IDE_PORT
  const base = join(process.env.LOCALAPPDATA || '', '微信开发者工具', 'User Data')
  if (!existsSync(base)) return ''
  for (const dir of readdirSync(base)) {
    const f = join(base, dir, 'Default', '.ide')
    if (!existsSync(f)) continue
    const port = readFileSync(f, 'utf8').trim()
    try {
      const res = await fetch(`http://127.0.0.1:${port}/v2/islogin`, { signal: AbortSignal.timeout(2000) })
      if (res.ok) return port
    } catch {
      // 这个用户目录的开发者工具没在运行
    }
  }
  return ''
}

function fail(msg) {
  console.error(msg)
  process.exit(1)
}
