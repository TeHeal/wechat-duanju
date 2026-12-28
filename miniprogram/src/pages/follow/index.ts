// 追剧：我的追剧、最近观看。点「继续看」从上次的集接着播；每次进入页面静默刷新当前子页。
// 规格见 docs/specs/0006-follow-and-history.md。
import { syncTabBar } from '../../utils/tabbar'
import { confirm, toast } from '../../utils/feedback'
import { openDrama, takePendingFollowTab } from '../../utils/nav'
import { toWatchView } from '../../utils/drama'
import type { WatchView } from '../../utils/drama'
import { RequestScope } from '../../services/request'
import { PagedList, emptyPaged, prefixed } from '../../services/paged-list'
import { shouldRefresh } from '../../utils/freshness'
import { toastError } from '../../services/errors'
import { FOLLOW_DATA, clearHistory, listFollows, listHistory } from '../../services/follow'
import type { WatchPage } from '../../services/follow'
import { openPlayer } from '../../player/player'

type Key = 'following' | 'history'
const KEYS: Key[] = ['following', 'history']

Page({
  scope: null as RequestScope | null,
  lists: {} as Record<Key, PagedList<WatchView>>,
  opening: false,
  data: {
    active: 0,
    tabs: [
      { key: 'following', label: '我的追剧' },
      { key: 'history', label: '最近观看' },
    ],
    following: emptyPaged<WatchView>(),
    history: emptyPaged<WatchView>(),
  },
  onLoad() {
    this.scope = new RequestScope()
    const fetchers: Record<Key, (c: string | null, s?: RequestScope) => Promise<WatchPage>> = { following: listFollows, history: listHistory }
    for (const k of KEYS) {
      this.lists[k] = new PagedList<WatchView>(
        async (cursor) => {
          const page = await fetchers[k](cursor, this.scope ?? undefined)
          return { items: page.items.map(toWatchView), nextCursor: page.nextCursor }
        },
        (p) => this.setData(prefixed(k, p)),
      )
    }
  },
  onUnload() {
    this.scope?.dispose()
  },
  onShow() {
    syncTabBar(this, 2)
    const tab = takePendingFollowTab()
    if (tab >= 0 && tab !== this.data.active) this.setData({ active: tab })
    // 在详情页、播放器里追剧或看剧后回来要看到最新的（这些操作会标记过期）；没变化时 1 分钟内不重复刷新。
    // 有内容时静默刷新，没有时整页加载
    const list = this.current()
    if (!list.state.loaded || shouldRefresh(`${FOLLOW_DATA}:${this.data.active}`, 60_000)) void list.refresh(list.state.items.length > 0)
  },
  current(): PagedList<WatchView> {
    return this.lists[KEYS[this.data.active] ?? 'following']
  },
  onTabChange(e: WechatMiniprogram.CustomEvent<{ index: number }>) {
    this.setData({ active: e.detail.index })
    const list = this.current()
    if (!list.state.loaded) void list.refresh()
  },
  async onPullDownRefresh() {
    const err = await this.current().refresh(true)
    wx.stopPullDownRefresh()
    if (err) toast(err.text)
  },
  onReachBottom() {
    void this.current().loadMore()
  },
  onRetry() {
    void this.current().retry()
  },
  onOpen(e: WechatMiniprogram.CustomEvent<{ id: string }>) {
    if (e.detail.id) openDrama(e.detail.id)
  },
  async onPlay(e: WechatMiniprogram.CustomEvent<{ id: string; no: number }>) {
    if (this.opening || !e.detail.id) return
    this.opening = true
    try {
      await openPlayer(e.detail.id, e.detail.no)
    } catch (err) {
      toastError(err, 'follow.play')
    } finally {
      this.opening = false
    }
  },
  async onClearHistory() {
    const ok = await confirm({ title: '清空最近观看？', content: '清空后不能恢复，追剧列表不受影响', confirmText: '清空', danger: true })
    if (!ok) return
    try {
      await clearHistory()
      void this.lists.history.refresh()
    } catch (err) {
      toastError(err, 'follow.clear')
    }
  },
  goTheater() {
    wx.switchTab({ url: '/pages/theater/index' })
  },
})
