// 页面跳转：路径集中在这里，改目录时只改一处。
export const routes = {
  detail: '/packages/drama/detail/index',
  search: '/packages/search/index',
} as const

export function openDrama(id: string): void {
  wx.navigateTo({ url: `${routes.detail}?id=${encodeURIComponent(id)}` })
}

export function openSearch(): void {
  wx.navigateTo({ url: routes.search })
}

// switchTab 不能带参数：用一个待处理标记告诉「追剧」页打开哪个子页（0 我的追剧，1 最近观看）
let pendingFollowTab = -1

/** 打开「追剧」Tab 的最近观看。 */
export function openHistory(): void {
  pendingFollowTab = 1
  wx.switchTab({ url: '/pages/follow/index' })
}

/** 「追剧」页 onShow 时取走待处理的子页，没有返回 -1。 */
export function takePendingFollowTab(): number {
  const t = pendingFollowTab
  pendingFollowTab = -1
  return t
}
