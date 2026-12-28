// 搜索：输入即搜（防抖），回车记入历史；空关键词时显示搜索历史和热搜榜。
import { toCardView, highlight } from '../../utils/drama'
import type { CardView, TitlePart } from '../../utils/drama'
import { confirm } from '../../utils/feedback'
import { openDrama } from '../../utils/nav'
import { RequestScope } from '../../services/request'
import { PagedList, emptyPaged, prefixed } from '../../services/paged-list'
import { logError } from '../../services/errors'
import { listDramas, searchDramas } from '../../services/drama'
import { clearHistory, loadHistory, pushHistory } from '../../services/search-history'

type Result = CardView & { parts: TitlePart[] }

const DEBOUNCE_MS = 300

Page({
  scope: null as RequestScope | null,
  list: null as PagedList<Result> | null,
  timer: 0 as number,
  data: {
    keyword: '',
    searched: '',
    history: [] as string[],
    hot: [] as CardView[],
    result: emptyPaged<Result>(),
  },
  onLoad() {
    this.scope = new RequestScope()
    this.list = new PagedList<Result>(
      async (cursor) => {
        const k = this.data.searched
        const page = await searchDramas(k, cursor, this.scope ?? undefined)
        return { items: page.items.map((d) => ({ ...toCardView(d), parts: highlight(d.title, k) })), nextCursor: page.nextCursor }
      },
      (p) => this.setData(prefixed('result', p)),
    )
    this.setData({ history: loadHistory() })
    this.loadHot()
  },
  onUnload() {
    clearTimeout(this.timer)
    this.scope?.dispose()
  },
  async loadHot() {
    try {
      const page = await listDramas({ tab: 'ranking', limit: 10 }, this.scope ?? undefined)
      this.setData({ hot: page.items.map(toCardView) })
    } catch (err) {
      logError('search.loadHot', err) // 热搜只是推荐，失败不打扰用户
    }
  },
  // ui-search-bar 的 bind:input，detail 就是文字；也兼容原生 input 的 { value }（e2e 用这种形状调用）
  onInput(e: { detail: string | { value?: string } }) {
    const d = e.detail
    const keyword = typeof d === 'string' ? d : (d?.value ?? '')
    this.setData({ keyword })
    clearTimeout(this.timer)
    this.timer = setTimeout(() => this.run(keyword), DEBOUNCE_MS) as unknown as number
  },
  onConfirm() {
    clearTimeout(this.timer)
    const k = this.data.keyword.trim()
    if (!k) return
    this.setData({ history: pushHistory(k) })
    if (k !== this.data.searched) this.run(k)
  },
  run(keyword: string) {
    const k = keyword.trim()
    this.setData({ searched: k })
    if (k) this.list?.refresh()
  },
  onClear() {
    clearTimeout(this.timer)
    this.setData({ keyword: '', searched: '' })
  },
  // ui-chip 的 bind:press，关键词放在 data-k 上
  onHistory(e: WechatMiniprogram.CustomEvent) {
    const k = String(e.currentTarget.dataset.k)
    this.setData({ keyword: k, history: pushHistory(k) })
    this.run(k)
  },
  async onClearHistory() {
    if (!(await confirm({ title: '清空搜索历史？', confirmText: '清空' }))) return
    clearHistory()
    this.setData({ history: [] })
  },
  onHot(e: WechatMiniprogram.TouchEvent) {
    openDrama(String(e.currentTarget.dataset.id))
  },
  onReachBottom() {
    if (this.data.searched) this.list?.loadMore()
  },
  onRetry() {
    this.list?.retry()
  },
})
