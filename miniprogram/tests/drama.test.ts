import { beforeEach, describe, expect, it, vi } from 'vitest'
import { categoryName, episodeRanges, highlight, toCardView } from '../src/utils/drama'
import { clearHistory, loadHistory, pushHistory } from '../src/services/search-history'

describe('utils/drama', () => {
  it('toCardView 计算角标、集数、热度', () => {
    const v = toCardView({ id: 'd1', title: 'x', coverUrl: '', tags: [], status: 'finished', totalEpisodes: 80, heat: 32800000, badge: 'hot' })
    expect(v.badgeText).toBe('热播')
    expect(v.episodesText).toBe('全80集')
    expect(v.heatText).toBe('3280万')
    expect(toCardView({ ...v, badge: 'none', status: 'ongoing' }).badgeText).toBe('')
  })
  it('highlight 只高亮第一个命中，不区分大小写', () => {
    expect(highlight('重生八零，重生', '重生')).toEqual([
      { text: '重生', hit: true },
      { text: '八零，重生', hit: false },
    ])
    expect(highlight('Love 物语', 'love')[0]).toEqual({ text: 'Love', hit: true })
    expect(highlight('abc', 'z')).toEqual([{ text: 'abc', hit: false }])
    expect(highlight('abc', ' ')).toEqual([{ text: 'abc', hit: false }])
  })
  it('episodeRanges 每 30 集一组', () => {
    expect(episodeRanges(80).map((r) => r.label)).toEqual(['1-30', '31-60', '61-80'])
    expect(episodeRanges(30)).toHaveLength(1)
    expect(episodeRanges(0)).toEqual([])
  })
  it('categoryName', () => {
    expect(categoryName('costume')).toBe('古装')
    expect(categoryName('nope')).toBe('')
  })
})

describe('services/search-history', () => {
  let store: unknown = ''
  beforeEach(() => {
    store = ''
    vi.mocked(wx.getStorageSync).mockImplementation(() => store)
    vi.mocked(wx.setStorageSync).mockImplementation((_k: string, v: unknown) => {
      store = v
    })
    vi.mocked(wx.removeStorageSync).mockImplementation(() => {
      store = ''
    })
  })
  it('最新的在前、去重、最多 10 条', () => {
    for (let i = 0; i < 12; i++) pushHistory(`k${i}`)
    pushHistory('k5')
    const h = loadHistory()
    expect(h).toHaveLength(10)
    expect(h[0]).toBe('k5')
    expect(h.filter((x) => x === 'k5')).toHaveLength(1)
    expect(pushHistory('  ')).toEqual(h)
    clearHistory()
    expect(loadHistory()).toEqual([])
  })
  it('存储里是坏数据时返回空', () => {
    store = { bad: true }
    expect(loadHistory()).toEqual([])
  })
})
