// 我的：头像昵称、泡泡、会员、常用入口。
import { syncTabBar } from '../../utils/tabbar'
import { openHistory } from '../../utils/nav'
import { shouldRefresh } from '../../utils/freshness'
import { isDevelop } from '../../config/env'
import { logError } from '../../services/errors'
import { RequestScope } from '../../services/request'
import { formatCoins, formatDate } from '../../utils/format'
import { bindStore } from '../../stores/store'
import { session, setUser } from '../../stores/session'
import { getMe } from '../../services/user'
import { refreshWallet, wallet } from '../../stores/wallet'
import { member, refreshMember } from '../../stores/member'

// Tab 页同一时间只该有一个实例；系统重启页面（reLaunch）时新实例的 onLoad 可能先于旧实例的 onUnload，
// 所以记下当前实例，旧实例卸载时不去动新实例的请求和列表。
let owner: unknown = null
let scope: RequestScope | null = null
let unbinds: Array<() => void> = []

Page({
  data: {
    coins: '—',
    vipActive: false,
    vipExpire: '',
    nickname: '',
    avatar: '',
    isDev: false,
  },
  onLoad() {
    scope?.dispose()
    unbinds.forEach((fn) => fn())
    // eslint-disable-next-line @typescript-eslint/no-this-alias -- 只用来比较是不是同一个页面实例
    owner = this
    scope = new RequestScope()
    unbinds = [
      bindStore(this, session, (s) => ({ nickname: s.user?.nickname ?? '', avatar: s.user?.avatarUrl ?? '' })),
      bindStore(this, wallet, (s) => ({ coins: s.loaded ? formatCoins(s.balance) : '—' })),
      bindStore(this, member, (s) => ({ vipActive: s.active, vipExpire: s.expireAt > 0 ? formatDate(s.expireAt) : '' })),
    ]
    this.setData({ isDev: isDevelop() })
  },
  onUnload() {
    if (owner !== this) return
    owner = null
    scope?.dispose()
    scope = null
    unbinds.forEach((fn) => fn())
    unbinds = []
  },
  onShow() {
    syncTabBar(this, 3)
    // 充值、开会员、改资料后对应的状态会直接更新，这里只做兜底刷新：30 秒内来回切 Tab 不重复请求
    if (!shouldRefresh('mine', 30_000)) return
    this.refreshMe()
    refreshWallet(scope ?? undefined).catch((err: unknown) => logError('mine.wallet', err))
    refreshMember(scope ?? undefined).catch((err: unknown) => logError('mine.member', err))
  },
  async refreshMe() {
    try {
      setUser(await getMe(scope ?? undefined))
    } catch (err) {
      logError('mine.refreshMe', err)
    }
  },
  openProfile() {
    wx.navigateTo({ url: '/packages/user/profile/index' })
  },
  onRecharge() {
    wx.navigateTo({ url: '/packages/wallet/recharge/index' })
  },
  openMember() {
    wx.navigateTo({ url: '/packages/member/index' })
  },
  openHistory() {
    openHistory()
  },
  openTxns() {
    wx.navigateTo({ url: '/packages/wallet/txns/index' })
  },
  openHelp() {
    wx.navigateTo({ url: '/packages/about/help/index' })
  },
  openSettings() {
    wx.navigateTo({ url: '/packages/about/settings/index' })
  },
  openDoc(e: WechatMiniprogram.CustomEvent) {
    const doc = String((e.currentTarget as { dataset?: { doc?: string } }).dataset?.doc ?? '')
    wx.navigateTo({ url: `/packages/about/doc/index?doc=${doc}` })
  },
  openDemo() {
    wx.navigateTo({ url: '/packages/dev/components/index' })
  },
})
