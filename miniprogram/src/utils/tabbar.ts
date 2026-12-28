// 同步自定义 TabBar 的选中项。每个 Tab 页在 onShow 里调用。
// immersive 为 true 时 TabBar 用深色（推荐页全屏视频）。

interface TabBarHost {
  getTabBar?: () => { setData(d: Record<string, unknown>): void } | undefined | null
}

export function syncTabBar(page: unknown, index: number, immersive = false): void {
  const host = page as TabBarHost
  const bar = typeof host.getTabBar === 'function' ? host.getTabBar() : null
  bar?.setData({ selected: index, immersive })
}
