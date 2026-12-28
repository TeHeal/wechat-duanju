// 页面数据的"新鲜度"：Tab 页每次显示都全量刷新太浪费，这里记下各块数据上次刷新的时间。
// 数据确实变了（追剧、看剧、清空历史……）时调用 markStale，下次显示必定刷新；否则一段时间内不重复刷新。

const refreshedAt = new Map<string, number>()

/** 这块数据已经变了，下次显示时要刷新。 */
export function markStale(key: string): void {
  refreshedAt.delete(key)
}

/** 是否需要刷新；需要时同时记下本次刷新时间。 */
export function shouldRefresh(key: string, maxAgeMs: number, now = Date.now()): boolean {
  const t = refreshedAt.get(key)
  if (t !== undefined && now - t < maxAgeMs) return false
  refreshedAt.set(key, now)
  return true
}
