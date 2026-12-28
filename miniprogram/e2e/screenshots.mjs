// 自动化截图：用微信开发者工具打开项目，逐个页面截图到 e2e/screenshots/（不提交）。
// 前提：开发者工具已扫码登录，并在「设置 → 安全设置」打开了服务端口。
// 用法：npm run e2e    （可用环境变量 WECHAT_DEVTOOLS_CLI 指定 cli.bat 路径）
import automator from 'miniprogram-automator'
import { execFileSync } from 'node:child_process'
import { existsSync, mkdirSync, readFileSync, readdirSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const sleep = (ms) => new Promise((r) => setTimeout(r, ms))
const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const outDir = join(root, 'e2e/screenshots')
const cliPath = process.env.WECHAT_DEVTOOLS_CLI || 'C:/Program Files (x86)/Tencent/微信web开发者工具/cli.bat'

// 本地调试需要关闭合法域名校验（个人设置，不提交）
const privateCfg = join(root, 'project.private.config.json')
if (!existsSync(privateCfg)) {
  writeFileSync(privateCfg, JSON.stringify({ setting: { urlCheck: false } }, null, 2) + '\n')
}
mkdirSync(outDir, { recursive: true })

async function findIdePort() {
  const base = join(process.env.LOCALAPPDATA || '', '微信开发者工具', 'User Data')
  if (!existsSync(base)) return null
  for (const dir of readdirSync(base)) {
    const f = join(base, dir, 'Default', '.ide')
    if (!existsSync(f)) continue
    const p = readFileSync(f, 'utf8').trim()
    try {
      await fetch(`http://127.0.0.1:${p}/`, { signal: AbortSignal.timeout(1500) })
      return p // 有响应（不论状态码）就说明服务端口在监听
    } catch {
      // 没在监听，试下一个
    }
  }
  return null
}

async function backendUp() {
  try {
    const res = await fetch('http://127.0.0.1:8088/api/v1/healthz')
    return res.ok
  } catch {
    return false
  }
}

const failures = []
function check(ok, msg) {
  console.log(`${ok ? '  [通过]' : '  [失败]'} ${msg}`)
  if (!ok) failures.push(msg)
}

const up = await backendUp()
if (!up) console.warn('提示：本地后端未启动（server/ 下 go run ./cmd/server），「我的」页会显示"服务未连接"')

// 打开项目并开启自动化端口，再连接。
// 开发者工具可能有多个用户目录，各自记录服务端口；命令行只认其中一个，不一定是正在运行的那个。
// 所以优先找到正在监听的服务端口，直接调它的 HTTP 接口（/v2/auto）；找不到再退回命令行。
const port = Number(process.env.AUTO_PORT || 9420)
const idePort = process.env.WECHAT_IDE_PORT || (await findIdePort())
if (idePort) {
  const q = new URLSearchParams({ project: root, autoPort: String(port), trustProject: 'true' })
  const res = await fetch(`http://127.0.0.1:${idePort}/v2/auto?${q}`)
  const text = await res.text()
  if (!res.ok) throw new Error(`开发者工具开启自动化失败（端口 ${idePort}）：${text}`)
  console.log(`开发者工具服务端口 ${idePort}：${text}`)
} else {
  // 新版 Node 在 Windows 上不允许直接 spawn .bat，用 PowerShell 调命令行
  const cliArgs = ['auto', '--project', root, '--auto-port', String(port), '--trust-project']
  if (process.platform === 'win32') {
    const quoted = cliArgs.map((a) => `'${a}'`).join(' ')
    execFileSync('powershell.exe', ['-NoProfile', '-Command', `& '${cliPath}' ${quoted}`], { stdio: 'inherit' })
  } else {
    execFileSync(cliPath, cliArgs, { stdio: 'inherit' })
  }
}
const mp = await automator.connect({ wsEndpoint: `ws://127.0.0.1:${port}` })
// 小程序里的报错也算失败
const exceptions = []
mp.on('exception', (e) => exceptions.push(e.message || String(e)))
let pluginErrors = 0
mp.on('console', (m) => {
  const first = typeof m.args?.[0] === 'string' ? m.args[0] : ''
  if (m.type === 'error' && first.startsWith('[playlet-plugin]')) {
    pluginErrors++ // 插件内部日志（开发者工具里取不到视频时会刷屏），只计数
    return
  }
  if (m.type === 'error') console.log(`  [小程序 console.error] ${m.args?.map((a) => (typeof a === 'string' ? a : JSON.stringify(a))).join(' ')}`)
})
// automator 的 callMethod 在分包页面上找不到方法，下面用 evaluate 直接在小程序里调用页面方法
// 等项目编译完成、首页渲染
await sleep(6000)
// 已经在目标 Tab 时再 switchTab，开发者工具会报 getPageMetaByWebviewId 为 null
async function currentPage() {
  for (let i = 0; ; i++) {
    try {
      return await mp.currentPage()
    } catch (e) {
      // 页面还没渲染完时开发者工具取不到页面信息，稍等重试
      if (i >= 10) throw e
      await sleep(1000)
    }
  }
}

async function goTab(path) {
  const cur = await currentPage()
  return cur && `/${cur.path}` === path ? cur : mp.switchTab(path)
}

try {
  const tabs = [
    ['feed', '/pages/feed/index'],
    ['theater', '/pages/theater/index'],
    ['follow', '/pages/follow/index'],
    ['mine', '/pages/mine/index'],
  ]
  for (const [name, path] of tabs) {
    const page = await goTab(path)
    await sleep(name === 'feed' ? 3000 : 1500) // 推荐页等视频起播
    check(page.path === path.slice(1), `打开 ${path}`)
    await mp.screenshot({ path: join(outDir, `${name}.png`) })
  }

  // ---------- M3 剧目：推荐流、剧场、详情、搜索 ----------
  const callOnTop = (method, arg) => mp.evaluate((m, a) => { getCurrentPages().slice(-1)[0][m](a) }, method, arg)
  const topData = (key) => mp.evaluate((k) => getCurrentPages().slice(-1)[0].data[k], key)

  const feed = await goTab('/pages/feed/index')
  await sleep(1000)
  const clips = (await feed.data('feed')).items
  check(clips.length > 0, `推荐流有片段（${clips.length} 条）`)
  await callOnTop('onChange', { detail: { current: 1 } })
  await feed.setData({ current: 1 })
  await sleep(2500)
  await mp.screenshot({ path: join(outDir, 'feed-2.png') })

  const theater = await goTab('/pages/theater/index')
  await sleep(1500)
  check((await theater.data('banners')).length > 0, '剧场有轮播')
  check((await theater.data('list')).items.length > 0, '剧场精选有剧')
  await mp.pageScrollTo(700)
  await sleep(800)
  await mp.screenshot({ path: join(outDir, 'theater-2.png') })
  await mp.pageScrollTo(0)
  await callOnTop('onTabChange', { detail: { index: 1 } })
  await sleep(1500)
  await mp.pageScrollTo(500)
  await sleep(800)
  await mp.screenshot({ path: join(outDir, 'theater-ranking.png') })
  await mp.pageScrollTo(0)

  await mp.navigateTo('/packages/drama/detail/index?id=d01')
  await sleep(2500)
  const drama = await topData('drama')
  check(drama && drama.mediaDramaId === '100001', `详情页加载《${drama && drama.title}》`)
  await mp.screenshot({ path: join(outDir, 'detail.png') })
  await mp.pageScrollTo(600)
  await sleep(800)
  await mp.screenshot({ path: join(outDir, 'detail-2.png') })
  await mp.navigateBack()

  await mp.navigateTo('/packages/search/index')
  await sleep(2500)
  check((await topData('hot')).length > 0, '搜索页有热搜榜')
  await mp.screenshot({ path: join(outDir, 'search.png') })
  await callOnTop('onInput', { detail: { value: '重生' } })
  await sleep(1500)
  check((await topData('result')).items.length > 0, '搜索“重生”有结果')
  await mp.screenshot({ path: join(outDir, 'search-result.png') })
  await mp.navigateBack()

  await goTab('/pages/mine/index')
  await sleep(1500)

  // 编辑资料：改昵称并保存，回到「我的」应显示新昵称
  await mp.navigateTo('/packages/user/profile/index')
  await sleep(1500) // 分包首次加载需要时间，等加载完再取当前页
  const profile = await mp.currentPage()
  check(profile.path === 'packages/user/profile/index', `打开编辑资料页（当前 ${profile.path}）`)
  const nick = `追剧达人${Date.now() % 1000}`
  await callOnTop('onNicknameInput', { detail: { value: nick } })
  await sleep(300)
  await mp.screenshot({ path: join(outDir, 'profile.png') })
  await callOnTop('onSave')
  await sleep(2500)
  const back = await mp.currentPage()
  check(back.path === 'pages/mine/index', `保存后返回「我的」（当前 ${back.path}）`)
  await sleep(500)
  check((await back.data('nickname')) === nick, `「我的」显示新昵称 ${nick}`)
  await mp.screenshot({ path: join(outDir, 'mine-after-profile.png') })

  // ---------- M5 钱包：充值页（开发桩直接到账）、泡泡明细、解锁面板 ----------
  await mp.navigateTo('/packages/wallet/recharge/index')
  await sleep(2500)
  check((await topData('packs')).length === 6, '充值页有 6 个档位')
  const before = Number(String(await topData('balance')).replace(/,/g, ''))
  await mp.screenshot({ path: join(outDir, 'recharge.png') })
  await callOnTop('onPick', { currentTarget: { dataset: { id: 'p68' } } })
  await callOnTop('onPay')
  await sleep(2500)
  const after = Number(String(await topData('balance')).replace(/,/g, ''))
  check(!up || after === before + 6800, `开发桩充值到账：${before} → ${after}`)
  await mp.screenshot({ path: join(outDir, 'recharge-paid.png') })
  await callOnTop('openTxns')
  await sleep(2000)
  check(!up || (await topData('txns')).items.length > 0, '泡泡明细有记录')
  await mp.screenshot({ path: join(outDir, 'txns.png') })
  await mp.navigateBack()
  await mp.navigateBack()
  await sleep(1000)
  const mineAfter = await currentPage()
  check(!up || (await mineAfter.data('coins')) !== '—', `「我的」显示泡泡余额 ${await mineAfter.data('coins')}`)
  await mp.screenshot({ path: join(outDir, 'mine-wallet.png') })

  // ---------- M6 追剧与历史 ----------
  await mp.navigateTo('/packages/drama/detail/index?id=d01')
  await sleep(2500)
  if (await topData('following')) await callOnTop('onFollow') // 上次运行已追：先取消，保证从未追开始
  await sleep(800)
  await callOnTop('onFollow')
  await sleep(1500)
  check(!up || (await topData('following')) === true, '详情页加入追剧')
  // 开发者工具里播放器取不到正片、不会上报进度，这里用小程序的登录令牌直接上报"看到第 7 集"
  if (up) {
    const token = await mp.evaluate(() => (wx.getStorageSync('dj.session') || {}).token || '')
    const res = await fetch('http://127.0.0.1:8088/api/v1/me/history', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ dramaId: 'd01', serialNo: 7 }),
    })
    check(res.ok, `上报观看进度（${res.status}）`)
  }
  await callOnTop('loadRelation')
  await sleep(1500)
  check(!up || (await topData('lastSerialNo')) === 7, '详情页显示「继续看第7集」')
  await mp.screenshot({ path: join(outDir, 'detail-continue.png') })
  await mp.navigateBack()
  await sleep(800)

  await goTab('/pages/follow/index')
  await sleep(2500)
  if ((await topData('active')) !== 0) await callOnTop('onTabChange', { detail: { index: 0 } })
  await sleep(1000)
  const followItems = (await topData('following')).items
  check(!up || followItems.some((x) => x.id === 'd01'), `「我的追剧」有《${followItems[0] && followItems[0].title}》`)
  await mp.screenshot({ path: join(outDir, 'follow.png') })
  await callOnTop('onTabChange', { detail: { index: 1 } })
  await sleep(2000)
  const hist = (await topData('history')).items
  check(!up || (hist[0] && hist[0].lastSerialNo === 7), `「最近观看」显示看到第 ${hist[0] && hist[0].lastSerialNo} 集`)
  await mp.screenshot({ path: join(outDir, 'follow-history.png') })
  await callOnTop('onTabChange', { detail: { index: 0 } })

  // ---------- M7 会员（开发桩直接开通）----------
  await mp.navigateTo('/packages/member/index')
  await sleep(2500)
  check((await topData('plans')).length === 4, '会员页有 4 个套餐')
  await mp.screenshot({ path: join(outDir, 'member.png') })
  await callOnTop('onBuy')
  await sleep(2500)
  check(!up || (await topData('active')) === true, `开通会员，有效期至 ${await topData('expireText')}`)
  await mp.screenshot({ path: join(outDir, 'member-active.png') })
  if (up) {
    const token = await mp.evaluate(() => (wx.getStorageSync('dj.session') || {}).token || '')
    const res = await fetch('http://127.0.0.1:8088/api/v1/dramas/d01/episodes/30/access', { headers: { Authorization: `Bearer ${token}` } })
    const body = await res.json()
    check(body.data && body.data.canPlay === true, '会员可以直接看付费的第 30 集')
  }
  await mp.navigateBack()
  await sleep(1000)
  await goTab('/pages/mine/index')
  await sleep(1500)
  check(!up || (await topData('vipActive')) === true, `「我的」显示会员有效期至 ${await topData('vipExpire')}`)
  await mp.screenshot({ path: join(outDir, 'mine-vip.png') })

  // ---------- M8 设置、帮助、协议 ----------
  await callOnTop('openSettings')
  await sleep(2500)
  const version = await topData('version')
  check(up ? /服务 \S+/.test(version) : true, `设置页显示版本：${version}`)
  await mp.screenshot({ path: join(outDir, 'settings.png') })
  await mp.navigateBack()
  await callOnTop('openHelp')
  await sleep(1500)
  await callOnTop('onToggle', { currentTarget: { dataset: { i: 1 } } })
  await sleep(500)
  await mp.screenshot({ path: join(outDir, 'help.png') })
  await mp.navigateBack()
  for (const doc of ['agreement', 'privacy', 'minor']) {
    await mp.navigateTo(`/packages/about/doc/index?doc=${doc}`)
    await sleep(1200)
    const d = await topData('doc')
    check(d && d.sections.length > 0, `${d && d.title}有内容`)
    if (doc === 'privacy') await mp.screenshot({ path: join(outDir, 'privacy.png') })
    await mp.navigateBack()
  }

  const demo = await mp.navigateTo('/packages/dev/components/index')
  await sleep(1500)
  for (let i = 0; i < 4; i++) {
    await mp.pageScrollTo(i * 1100)
    await sleep(600)
    await mp.screenshot({ path: join(outDir, `demo-${i + 1}.png`) })
  }
  await demo.setData({ sheet: true })
  await sleep(800)
  await mp.screenshot({ path: join(outDir, 'demo-sheet.png') })
  await demo.setData({ sheet: false })
  await mp.pageScrollTo(99999)
  await sleep(800)
  await mp.screenshot({ path: join(outDir, 'charge-dialog.png') })
  // ---------- M4 播放（放在最后：插件页不完全受自动化控制，进去后返回可能失败）----------
  await mp.navigateTo('/packages/drama/detail/index?id=d01')
  await sleep(2000)
  // 点「免费看第1集」应取到票据并跳到官方播放器插件页
  await callOnTop('onPlay')
  await sleep(5000)
  const player = await currentPage()
  check(player.path.includes('playlet'), `跳转官方播放器（当前 ${player.path}）`)
  await mp.screenshot({ path: join(outDir, 'player.png') }).catch((e) => console.log(`  [提示] 播放页截图失败：${e.message}`))
} finally {
  await mp.close()
}

if (pluginErrors) console.log(`  [提示] 播放器插件报错 ${pluginErrors} 条（开发者工具里取不到正片属正常，以真机为准）`)
for (const e of exceptions) check(false, `小程序异常：${e}`)
console.log(`截图已保存到 ${outDir}`)
if (failures.length) {
  console.error(`有 ${failures.length} 项失败`)
  process.exit(1)
}
