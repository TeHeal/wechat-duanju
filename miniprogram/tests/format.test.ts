import { describe, expect, it } from 'vitest'
import { formatCoins, formatCount, formatDuration, formatEpisodes, formatYuan } from '../src/utils/format'

describe('format', () => {
  it('formatYuan', () => {
    expect(formatYuan(600)).toBe('6')
    expect(formatYuan(990)).toBe('9.9')
    expect(formatYuan(1234)).toBe('12.34')
    expect(formatYuan(0)).toBe('0')
  })
  it('formatCoins', () => {
    expect(formatCoins(1280)).toBe('1,280')
    expect(formatCoins(999)).toBe('999')
  })
  it('formatCount', () => {
    expect(formatCount(9999)).toBe('9999')
    expect(formatCount(12345)).toBe('1.2万')
    expect(formatCount(99999)).toBe('9.9万')
    expect(formatCount(100000)).toBe('10万')
    expect(formatCount(123456789)).toBe('1.2亿')
  })
  it('formatEpisodes', () => {
    expect(formatEpisodes(80, true)).toBe('全80集')
    expect(formatEpisodes(12, false)).toBe('更新至12集')
  })
  it('formatDuration', () => {
    expect(formatDuration(83)).toBe('01:23')
    expect(formatDuration(3723)).toBe('1:02:03')
  })
})
