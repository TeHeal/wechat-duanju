// 设置：清除搜索历史、清除缓存、协议与隐私、关于（版本）。
import { confirm, toast } from '../../../utils/feedback'
import { APP_INFO } from '../../../config/app-info'
import { RequestScope } from '../../../services/request'
import { getHealth } from '../../../services/health'
import { logError } from '../../../services/errors'
import { clearHistory } from '../../../services/search-history'

// 清缓存时保留登录态，避免清完要重新登录
const KEEP_KEYS = ['dj.session']

function appVersion(): string {
  try {
    return wx.getAccountInfoSync().miniProgram.version || '开发版'
  } catch {
    return '开发版'
  }
}

Page({
  scope: null as RequestScope | null,
  data: { name: APP_INFO.name, operator: APP_INFO.operator, version: '', cacheText: '' },
  onLoad() {
    this.scope = new RequestScope()
    this.setData({ version: appVersion() })
    this.loadVersion()
    this.measure()
  },
  onUnload() {
    this.scope?.dispose()
  },
  async loadVersion() {
    try {
      const h = await getHealth(this.scope ?? undefined)
      this.setData({ version: `${appVersion()} · 服务 ${h.version}` })
    } catch (err) {
      logError('settings.version', err)
    }
  },
  measure() {
    try {
      const info = wx.getStorageInfoSync()
      this.setData({ cacheText: `${info.currentSize} KB` })
    } catch {
      this.setData({ cacheText: '' })
    }
  },
  onClearSearch() {
    clearHistory()
    toast('搜索历史已清除', 'success')
    this.measure()
  },
  async onClearCache() {
    const ok = await confirm({ title: '清除缓存？', content: '会清除本机保存的搜索历史等数据，不影响已购买的剧集和泡泡', confirmText: '清除' })
    if (!ok) return
    try {
      const { keys } = wx.getStorageInfoSync()
      keys.filter((k) => !KEEP_KEYS.includes(k)).forEach((k) => wx.removeStorageSync(k))
      toast('缓存已清除', 'success')
    } catch (err) {
      logError('settings.clearCache', err)
      toast('清除失败，请稍后再试')
    }
    this.measure()
  },
  openDoc(e: WechatMiniprogram.CustomEvent) {
    const doc = String((e.currentTarget as { dataset?: { doc?: string } }).dataset?.doc ?? '')
    wx.navigateTo({ url: `/packages/about/doc/index?doc=${doc}` })
  },
})
