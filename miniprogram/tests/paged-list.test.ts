import { describe, expect, it } from 'vitest'
import { PagedList, prefixed } from '../src/services/paged-list'
import type { PagedPatch, PageResult } from '../src/services/paged-list'
import { ApiError } from '../src/services/errors'

function deferred<T>() {
  let resolve!: (v: T) => void
  let reject!: (e: unknown) => void
  const promise = new Promise<T>((a, b) => { resolve = a; reject = b })
  return { promise, resolve, reject }
}

describe('PagedList', () => {
  it('首页 → 翻页 → 到底', async () => {
    const pages: Record<string, PageResult<number>> = { first: { items: [1, 2], nextCursor: 'c2' }, c2: { items: [3], nextCursor: null } }
    const list = new PagedList<number>(async (c) => pages[c ?? 'first']!, () => {})
    await list.refresh()
    expect(list.state).toMatchObject({ items: [1, 2], footer: 'idle', loaded: true })
    await list.loadMore()
    expect(list.state).toMatchObject({ items: [1, 2, 3], footer: 'end' })
    await list.loadMore()
    expect(list.state.items).toEqual([1, 2, 3])
  })

  it('只下发变化的字段：翻页时逐条追加，不重传已有内容', async () => {
    const pages: Record<string, PageResult<number>> = { first: { items: [1, 2], nextCursor: 'c2' }, c2: { items: [3], nextCursor: null } }
    const patches: PagedPatch[] = []
    const list = new PagedList<number>(async (c) => pages[c ?? 'first']!, (p) => patches.push(p))
    await list.refresh()
    expect(patches[patches.length - 1]).toMatchObject({ items: [1, 2], loaded: true, status: 'ready' })
    patches.length = 0
    await list.loadMore()
    expect(patches).toEqual([{ footer: 'loading' }, { 'items[2]': 3, footer: 'end' }])
    expect(prefixed('feed', { 'items[2]': 3 })).toEqual({ 'feed.items[2]': 3 })
  })

  it('整页状态：加载中 → 空', async () => {
    const list = new PagedList<number>(async () => ({ items: [] }), () => {})
    const p = list.refresh()
    expect(list.state.status).toBe('loading')
    await p
    expect(list.state.status).toBe('empty')
  })

  it('首页失败整页报错；重试成功后恢复', async () => {
    let n = 0
    const list = new PagedList<number>(async () => {
      if (n++ === 0) throw ApiError.network('timeout')
      return { items: [1] }
    }, () => {})
    await list.refresh()
    expect(list.state.error?.kind).toBe('network')
    await list.retry()
    expect(list.state).toMatchObject({ items: [1], error: null, footer: 'end' })
  })

  it('翻页失败只在底部提示，保留已有内容', async () => {
    let n = 0
    const list = new PagedList<number>(async () => {
      if (n++ === 1) throw ApiError.network('timeout')
      return { items: [n], nextCursor: 'more' }
    }, () => {})
    await list.refresh()
    await list.loadMore()
    expect(list.state).toMatchObject({ items: [1], footer: 'error', error: null })
    await list.retry()
    expect(list.state.items).toEqual([1, 3])
  })

  it('过期的响应被丢弃', async () => {
    const slow = deferred<PageResult<string>>()
    let first = true
    const list = new PagedList<string>(() => {
      if (first) { first = false; return slow.promise }
      return Promise.resolve({ items: ['new'] })
    }, () => {})
    const p1 = list.refresh()
    await list.refresh()
    slow.resolve({ items: ['old'] })
    await p1
    expect(list.state.items).toEqual(['new'])
  })

  it('下拉刷新失败时保留内容并返回提示', async () => {
    let n = 0
    const list = new PagedList<number>(async () => {
      if (n++ === 1) throw ApiError.network('timeout')
      return { items: [1] }
    }, () => {})
    await list.refresh()
    const h = await list.refresh(true)
    expect(h?.kind).toBe('network')
    expect(list.state).toMatchObject({ items: [1], refreshing: false, error: null })
  })
})
