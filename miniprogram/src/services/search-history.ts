// 搜索历史：只存在本机，最多 10 条，最新的在前。
const KEY = 'dj.search.history'
const MAX = 10

export function loadHistory(): string[] {
  try {
    const v: unknown = wx.getStorageSync(KEY)
    return Array.isArray(v) ? v.filter((x): x is string => typeof x === 'string').slice(0, MAX) : []
  } catch {
    return []
  }
}

export function pushHistory(keyword: string): string[] {
  const k = keyword.trim()
  if (!k) return loadHistory()
  const next = [k, ...loadHistory().filter((x) => x !== k)].slice(0, MAX)
  wx.setStorageSync(KEY, next)
  return next
}

export function clearHistory(): void {
  wx.removeStorageSync(KEY)
}
