// 官方播放器接入：跳转播放页、初始化解锁状态、进入未解锁集时问后端、弹解锁面板、泡泡解锁。
// 哪一集能看只由后端决定：前端只把后端加密好的 lockData 转交给插件。规格见 docs/specs/0004-playback-and-unlock.md。
import type { PlayletPageManager, PlayletPlugin } from '../../typings/playlet'
import { getEpisodeAccess, getPlayTicket } from '../services/play'
import type { EpisodeAccess, PlayTicket } from '../services/play'
import { unlockEpisode } from '../services/wallet'
import { reportWatch } from '../services/follow'
import { refreshWallet, setBalance } from '../stores/wallet'
import { logError } from '../services/errors'
import { reportClientEvent } from '../services/clientlog'
import { currentEnv } from '../config/env'

export const PLUGIN_APPID = 'wx94a6522b1d640c3b'

/** 开发版：播放器的每个事件和接入步骤都上报，排查"播放不了"；体验版、正式版只报错误（详细上报会拖慢播放）。 */
function verbose(): boolean {
  return currentEnv() === 'develop'
}

/** 插件给的集号有时是字符串（例如 onDataReport 里的 "1"），统一转成正整数；无效时返回 0。 */
export function toSerialNo(v: unknown): number {
  const n = typeof v === 'number' ? v : typeof v === 'string' ? Number(v) : NaN
  return Number.isInteger(n) && n > 0 ? n : 0
}

/** 播放器报错类事件（REQUEST_ERROR、VIDEO_ERROR、VIDEO_REMOVED 等）：上报后端写日志，便于排查播放不了。 */
export function isPlayerError(event: string): boolean {
  return /ERROR|REMOVED|FAIL/i.test(event)
}

/** 每个播放页（playerId）对应的剧目与最近一次判断结果，供解锁面板读取。 */
export interface PlayerState {
  id: string
  ticket: PlayTicket | null
  access: EpisodeAccess | null
}

const tickets = new Map<string, PlayTicket>() // 我们的剧目 ID → 最近一次票据
const players = new Map<string, PlayerState>()

let plugin: PlayletPlugin | null = null

export function playerState(playerId: string): PlayerState | undefined {
  return players.get(playerId)
}

export function pageManager(playerId: string): PlayletPageManager | null {
  if (!plugin || !playerId) return null // 不在播放器里（例如组件演示页）
  try {
    return plugin.PlayletManager.getPageManager(playerId) ?? null
  } catch {
    return null
  }
}

/** extParam 里带着我们自己的剧目 ID：id=d01 */
export function buildExtParam(id: string): string {
  return `id=${id}`
}

export function parseExtParam(ext: string | undefined): string {
  if (!ext) return ''
  let s = ext
  try {
    s = decodeURIComponent(ext)
  } catch {
    // 已经是解码后的
  }
  const m = /(?:^|&)id=([^&]+)/.exec(s)
  return m && m[1] ? m[1] : ''
}

export function playletUrl(t: PlayTicket, id: string): string {
  const q = [`dramaId=${encodeURIComponent(t.dramaId)}`, `srcAppid=${encodeURIComponent(t.srcAppid)}`]
  if (t.serialNo) q.push(`serialNo=${t.serialNo}`)
  q.push(`extParam=${encodeURIComponent(buildExtParam(id))}`)
  return `plugin-private://${PLUGIN_APPID}/pages/playlet/playlet?${q.join('&')}`
}

/** 打开播放器。serialNo 不传：从上次看到的集继续。失败时抛出，由调用方提示。 */
export async function openPlayer(id: string, serialNo?: number): Promise<void> {
  // 取票据要一次网络往返，先给反馈，免得用户以为没点上、连点
  wx.showLoading({ title: '加载中', mask: true })
  try {
    const t = await getPlayTicket(id, serialNo)
    tickets.set(id, t)
    await new Promise<void>((resolve, reject) => {
      wx.navigateTo({ url: playletUrl(t, id), success: () => resolve(), fail: reject })
    })
  } finally {
    wx.hideLoading() // 在调用方弹出错误提示之前关掉
  }
}

function freeList(t: PlayTicket) {
  return t.freeEpisodes > 0 ? [{ start_serial_no: 1, end_serial_no: Math.min(t.freeEpisodes, t.totalEpisodes) }] : []
}

function attach(playerId: string): void {
  try {
    attachInner(playerId)
  } catch (err) {
    logError('player.attach', err)
    reportClientEvent('player', 'ATTACH_FAIL', { message: err instanceof Error ? err.message : String(err) })
  }
}

function attachInner(playerId: string): void {
  if (!plugin) return
  const pm = plugin.PlayletManager.getPageManager(playerId)
  const info = pm.getInfo()
  const id = parseExtParam(info.extParam)
  if (verbose()) reportClientEvent('player', 'ATTACH', { ...info, id, pluginVersion: plugin.getPluginVersion?.() })
  if (!id) return // 不是从我们页面进来的（例如官方分发），没有我们的剧目 ID，保持插件默认行为
  const state: PlayerState = { id, ticket: tickets.get(id) ?? null, access: null }
  players.set(playerId, state)

  const init = (t: PlayTicket) => {
    state.ticket = t
    pm.setCanPlaySerialList({ data: t.lockData, freeList: freeList(t) })
    if (verbose()) reportClientEvent('player', 'INIT_LOCK', { freeList: freeList(t), lockDataLen: t.lockData.length, total: t.totalEpisodes })
  }
  if (state.ticket) init(state.ticket)
  else getPlayTicket(id).then(init, (err: unknown) => logError('player.ticket', err)) // 从分享卡片直接进入

  // 观看进度：开播、切集时上报当前集（同一集只报一次），供「最近观看」和"从上次的集继续"
  let reported = 0
  pm.onDataReport((e) => {
    if (verbose() || isPlayerError(e.event)) reportClientEvent('player', e.event, { ...e, dramaId: id })
    if (e.event !== 'START_PLAY' && e.event !== 'CHANGE_SERIAL') return
    const no = toSerialNo(e.serialNo)
    if (no < 1 || no === reported) return
    reported = no
    reportWatch(id, no).catch((err: unknown) => {
      reported = 0 // 下次再试
      logError('player.report', err)
    })
  })

  pm.onCheckIsCanPlay(async (p) => {
    // 余额和单集判断同时取：需要弹解锁面板时不用再串行等一次
    const wallet = refreshWallet().catch((err: unknown) => logError('player.wallet', err))
    try {
      const a = await getEpisodeAccess(id, toSerialNo(p.serialNo) || p.serialNo)
      state.access = a
      pm.isCanPlay({ serialNo: p.serialNo, data: a.lockData })
      if (!a.canPlay) {
        // 等余额到了再弹面板，避免弹出后内容跳动
        await wallet
        pm.emitCustomEvent('charge:update', a)
        pm.showChargeDialog()
      }
    } catch (err) {
      logError('player.check', err)
      pm.isCanPlay({ serialNo: p.serialNo, useLastStatus: true }) // 必须回复插件，否则一直转圈
    }
  })
}

/**
 * 用泡泡解锁当前集并继续播放。余额不足时抛出 status=402 的 ApiError（由解锁面板引导去充值）。
 * 成功后把新的 lockData 交给插件、关闭面板、刷新余额。
 */
export async function unlockWithCoins(playerId: string, serialNo: number): Promise<void> {
  const state = players.get(playerId)
  const pm = pageManager(playerId)
  if (!state || !pm) throw new Error('播放器未就绪')
  const a = await unlockEpisode(state.id, serialNo)
  state.access = a
  pm.isCanPlay({ serialNo, data: a.lockData })
  if (a.canPlay) pm.hideChargeDialog()
  // 接口带回了扣后余额就直接用；没带（例如重复请求）再在后台刷新，不挡住继续播放
  if (typeof a.balance === 'number') setBalance(a.balance)
  else refreshWallet().catch((err: unknown) => logError('player.wallet', err))
}

export const RECHARGE_PAGE = '/packages/wallet/recharge/index'
export const MEMBER_PAGE = '/packages/member/index'

function navigateFromPlayer(playerId: string, url: string): Promise<void> {
  const pm = pageManager(playerId)
  if (!pm) return Promise.reject(new Error('播放器未就绪'))
  return new Promise((resolve, reject) => {
    pm.navigateTo({ url, success: () => resolve(), fail: reject })
  })
}

/** 从播放器打开充值页；充值成功后充值页自动返回播放器。 */
export function openRechargeFromPlayer(playerId: string): Promise<void> {
  return navigateFromPlayer(playerId, `${RECHARGE_PAGE}?from=player`)
}

/** 从播放器打开会员页；开通成功后自动返回播放器。 */
export function openMemberFromPlayer(playerId: string): Promise<void> {
  return navigateFromPlayer(playerId, `${MEMBER_PAGE}?from=player`)
}

/** 权益变了（例如刚开通会员）：重新问后端这一集能不能看，能看就关闭面板继续播放。 */
export async function recheck(playerId: string, serialNo: number): Promise<boolean> {
  const state = players.get(playerId)
  const pm = pageManager(playerId)
  if (!state || !pm || serialNo < 1) return false
  const a = await getEpisodeAccess(state.id, serialNo)
  state.access = a
  pm.isCanPlay({ serialNo, data: a.lockData })
  if (a.canPlay) pm.hideChargeDialog()
  return a.canPlay
}

/** 在 App.onLaunch 里调用：注册播放页加载回调。插件不可用时（例如单元测试）什么都不做。 */
export function setupPlayer(): void {
  try {
    plugin = requirePlugin('playlet-plugin') as PlayletPlugin
  } catch (err) {
    logError('player.setup', err)
    reportClientEvent('player', 'SETUP_FAIL', { message: err instanceof Error ? err.message : String(err) })
    return
  }
  if (verbose()) plugin.setLoggerConfig?.({ info: true, debug: true, log: true, warn: true, error: true })
  plugin.onPageLoad((info) => attach(info.playerId))
}
