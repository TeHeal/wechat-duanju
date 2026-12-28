// 剧场：搜索入口、轮播、分类筛选、精选/排行/新剧/完结列表。规格见 docs/specs/0003-dramas-and-feed.md。
import { syncTabBar } from '../../utils/tabbar'
import { toast } from '../../utils/feedback'
import { openDrama, openSearch } from '../../utils/nav'
import { toCardView } from '../../utils/drama'
import type { CardView } from '../../utils/drama'
import { RequestScope } from '../../services/request'
import { PagedList, emptyPaged, prefixed } from '../../services/paged-list'
import type { ListSnapshot } from '../../services/paged-list'
import { humanize, logError } from '../../services/errors'
import type { Humanized } from '../../services/errors'
import { getTheater, listDramas } from '../../services/drama'
import type { Category, DramaTab } from '../../services/drama'

const TABS: { key: DramaTab; label: string }[] = [
  { key: 'featured', label: '精选' },
  { key: 'ranking', label: '排行' },
  { key: 'new', label: '新剧' },
  { key: 'finished', label: '完结' },
]

// Tab 页同一时间只该有一个实例；系统重启页面（reLaunch）时新实例的 onLoad 可能先于旧实例的 onUnload，
// 所以记下当前实例，旧实例卸载时不去动新实例的请求和列表。
let owner: unknown = null
let scope: RequestScope | null = null
let list: PagedList<CardView> | null = null
// 各「页签 + 分类」的列表快照：切回去立即显示，超过 SNAPSHOT_FRESH 才在后台静默刷新
const snapshots = new Map<string, ListSnapshot<CardView>>()
const SNAPSHOT_FRESH = 60_000

Page({
  data: {
    tabs: TABS,
    active: 0,
    banners: [] as CardView[],
    bannerIndex: 0,
    categories: [] as Category[],
    category: '',
    headError: null as Humanized | null,
    list: emptyPaged<CardView>(),
  },
  onLoad() {
    scope?.dispose()
    // eslint-disable-next-line @typescript-eslint/no-this-alias -- 只用来比较是不是同一个页面实例
    owner = this
    scope = new RequestScope()
    snapshots.clear()
    list = new PagedList<CardView>(
      async (cursor) => {
        const tab = TABS[this.data.active]?.key ?? 'featured'
        const page = await listDramas({ tab, category: this.data.category, cursor }, scope ?? undefined)
        return { items: page.items.map(toCardView), nextCursor: page.nextCursor }
      },
      (p) => this.setData(prefixed('list', p)),
    )
    this.loadHead()
    list.refresh()
  },
  onUnload() {
    if (owner !== this) return
    owner = null
    scope?.dispose()
    scope = null
    list = null
  },
  onShow() {
    syncTabBar(this, 1)
  },
  async loadHead(): Promise<Humanized | null> {
    try {
      const t = await getTheater(scope ?? undefined)
      this.setData({ banners: t.banners.map(toCardView), categories: t.categories, headError: null })
      return null
    } catch (err) {
      logError('theater.loadHead', err)
      const h = humanize(err)
      if (!this.data.banners.length) this.setData({ headError: h })
      return h.kind === 'aborted' ? null : h
    }
  },
  async onPullDownRefresh() {
    snapshots.clear()
    const [head, body] = await Promise.all([this.loadHead(), list?.refresh(true)])
    wx.stopPullDownRefresh()
    const err = body ?? head
    if (err) toast(err.text)
  },
  onReachBottom() {
    list?.loadMore()
  },
  onRetry() {
    list?.retry()
  },
  onTabChange(e: WechatMiniprogram.CustomEvent<{ index: number }>) {
    this.switchList({ active: e.detail.index })
  },
  listKey(): string {
    return `${this.data.active}|${this.data.category}`
  },
  /** 切换页签或分类：存下当前列表，有新切到的快照就立即显示，否则显示骨架屏重新加载 */
  switchList(change: { active?: number; category?: string }) {
    if (!list) return
    const snap = list.snapshot()
    if (snap) snapshots.set(this.listKey(), snap)
    this.setData(change)
    const cached = snapshots.get(this.listKey())
    if (cached) {
      list.restore(cached)
      if (Date.now() - cached.at > SNAPSHOT_FRESH) void list.refresh(true)
    } else {
      list.reset()
      void list.refresh()
    }
  },
  // ui-chip 的 bind:press，分类 key 放在 data-key 上
  onCategory(e: WechatMiniprogram.CustomEvent) {
    const key = String(e.currentTarget.dataset.key ?? '')
    if (key === this.data.category) return
    this.switchList({ category: key })
  },
  onBannerChange(e: WechatMiniprogram.SwiperChange) {
    this.setData({ bannerIndex: e.detail.current })
  },
  onBannerTap(e: WechatMiniprogram.TouchEvent) {
    openDrama(String(e.currentTarget.dataset.id))
  },
  onSearch() {
    openSearch()
  },
})
