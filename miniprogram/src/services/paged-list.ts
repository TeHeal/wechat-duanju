// 分页列表控制器：首页 / 翻页 / 下拉刷新 / 重试，丢弃过期响应。规格见 0001 第 9 节。
// onChange 收到的是"变了哪些字段"（翻页时只有新增的那几条），页面用 prefixed('list', patch) 加上自己的字段名后 setData，
// 不用每次把整个列表传一遍。页面 data 里先放好 emptyPaged() 作为初始值。

import { humanize, logError } from './errors'
import type { Humanized } from './errors'

export interface PageResult<T> {
  items: T[]
  /** 下一页游标；为空表示没有更多 */
  nextCursor?: string | null
}

export type Fetcher<T> = (cursor: string | null) => Promise<PageResult<T>>

/** 列表底部状态：加载更多中 / 翻页失败可重试 / 已到底 / 无 */
export type FooterState = 'idle' | 'loading' | 'error' | 'end'

/** 整页状态，直接交给 ui-state 的 status：首屏加载 / 出错 / 空 / 有内容 */
export type ListStatus = 'loading' | 'error' | 'empty' | 'ready'

/** setData 用的增量：键是相对列表的路径（items、items[12]、footer……） */
export type PagedPatch = Record<string, unknown>

export interface PagedState<T> {
  items: T[]
  /** 首次加载中（整页显示加载） */
  loading: boolean
  /** 下拉刷新中 */
  refreshing: boolean
  /** 首页失败（整页显示错误）；已有内容时为 null */
  error: Humanized | null
  footer: FooterState
  /** 是否至少成功加载过一次（用于区分"还没加载"和"空列表"） */
  loaded: boolean
  status: ListStatus
}

/** 页面 data 里列表的初始值 */
export function emptyPaged<T>(): PagedState<T> {
  return { items: [], loading: true, refreshing: false, error: null, footer: 'idle', loaded: false, status: 'loading' }
}

/** 给增量加上页面里的字段名：prefixed('list', { 'items[3]': x }) → { 'list.items[3]': x } */
export function prefixed(prefix: string, patch: PagedPatch): PagedPatch {
  const out: PagedPatch = {}
  for (const k of Object.keys(patch)) out[`${prefix}.${k}`] = patch[k]
  return out
}

function statusOf<T>(s: PagedState<T>): ListStatus {
  const empty = s.items.length === 0
  if (!empty) return 'ready'
  if (s.error) return 'error'
  return s.loaded && !s.loading ? 'empty' : 'loading'
}

/** 列表快照：切换筛选条件时存下当前列表，切回来立即显示 */
export interface ListSnapshot<T> {
  items: T[]
  cursor: string | null
  hasMore: boolean
  /** 拍快照的时间（毫秒） */
  at: number
}

export class PagedList<T> {
  private fetcher: Fetcher<T>
  private onChange: (patch: PagedPatch) => void
  private cursor: string | null = null
  private hasMore = true
  private gen = 0
  private busy = false
  state: PagedState<T> = { ...emptyPaged<T>(), loading: false }

  constructor(fetcher: Fetcher<T>, onChange: (patch: PagedPatch) => void) {
    this.fetcher = fetcher
    this.onChange = onChange
  }

  /** appendFrom：items 只是在末尾追加，从这个下标起逐条下发，不重传已有的 */
  private update(patch: Partial<PagedState<T>>, appendFrom?: number): void {
    const prevStatus = this.state.status
    this.state = { ...this.state, ...patch }
    this.state.status = statusOf(this.state)
    const out: PagedPatch = {}
    for (const k of Object.keys(patch) as Array<keyof PagedState<T>>) {
      if (k !== 'items') out[k] = this.state[k]
    }
    if (patch.items) {
      if (appendFrom === undefined) out.items = this.state.items
      else for (let i = appendFrom; i < this.state.items.length; i++) out[`items[${i}]`] = this.state.items[i]
    }
    if (this.state.status !== prevStatus) out.status = this.state.status
    this.onChange(out)
  }

  /**
   * 重新加载第一页。pull=true 表示下拉刷新：保留现有内容，失败时返回错误供页面轻提示。
   */
  async refresh(pull = false): Promise<Humanized | null> {
    const my = ++this.gen
    this.busy = true
    this.update(pull && this.state.items.length > 0
      ? { refreshing: true }
      : { loading: true, refreshing: pull, error: null, footer: 'idle' })
    try {
      const page = await this.fetcher(null)
      if (my !== this.gen) return null
      this.cursor = page.nextCursor ?? null
      this.hasMore = !!this.cursor
      this.update({ items: page.items, loading: false, refreshing: false, error: null, loaded: true, footer: this.hasMore ? 'idle' : 'end' })
      return null
    } catch (err) {
      if (my !== this.gen) return null
      logError('PagedList.refresh', err)
      const h = humanize(err)
      if (this.state.items.length > 0) {
        this.update({ loading: false, refreshing: false })
        return h.kind === 'aborted' ? null : h
      }
      this.update({ loading: false, refreshing: false, error: h.kind === 'aborted' ? null : h })
      return null
    } finally {
      if (my === this.gen) this.busy = false
    }
  }

  /** 加载下一页（滚动到底时调用）；正在加载、没有更多或首页失败时什么都不做。 */
  async loadMore(): Promise<void> {
    if (this.busy || !this.hasMore || !this.state.loaded || this.state.error) return
    const my = this.gen
    this.busy = true
    this.update({ footer: 'loading' })
    try {
      const page = await this.fetcher(this.cursor)
      if (my !== this.gen) return
      this.cursor = page.nextCursor ?? null
      this.hasMore = !!this.cursor
      this.update({ items: this.state.items.concat(page.items), footer: this.hasMore ? 'idle' : 'end' }, this.state.items.length)
    } catch (err) {
      if (my !== this.gen) return
      logError('PagedList.loadMore', err)
      this.update({ footer: humanize(err).kind === 'aborted' ? 'idle' : 'error' })
    } finally {
      if (my === this.gen) this.busy = false
    }
  }

  /** 当前列表的快照；还没成功加载过或首页失败时为 null。 */
  snapshot(): ListSnapshot<T> | null {
    if (!this.state.loaded || this.state.error) return null
    return { items: this.state.items, cursor: this.cursor, hasMore: this.hasMore, at: Date.now() }
  }

  /** 换成快照里的内容（丢弃进行中的请求）。 */
  restore(s: ListSnapshot<T>): void {
    this.gen++
    this.busy = false
    this.cursor = s.cursor
    this.hasMore = s.hasMore
    this.update({ items: s.items, loading: false, refreshing: false, error: null, loaded: true, footer: s.hasMore ? 'idle' : 'end' })
  }

  /** 清空成初始状态（丢弃进行中的请求），之后通常紧跟 refresh()，页面显示骨架屏而不是上一个筛选的旧内容。 */
  reset(): void {
    this.gen++
    this.busy = false
    this.cursor = null
    this.hasMore = true
    this.update({ items: [], loading: false, refreshing: false, error: null, loaded: false, footer: 'idle' })
  }

  /** 重试：首页失败就重新加载，翻页失败就再翻一次。 */
  retry(): Promise<unknown> {
    return this.state.error || !this.state.loaded ? this.refresh() : this.loadMore()
  }
}
