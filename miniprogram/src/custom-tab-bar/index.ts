// 自定义底部 Tab。选中项由各 Tab 页在 onShow 里通过 utils/tabbar 的 syncTabBar 设置。
Component({
  data: {
    selected: 0,
    immersive: false,
    list: [
      { path: '/pages/feed/index', text: '推荐', icon: 'feed', activeIcon: 'feed-fill' },
      { path: '/pages/theater/index', text: '剧场', icon: 'theater', activeIcon: 'theater-fill' },
      { path: '/pages/follow/index', text: '追剧', icon: 'follow', activeIcon: 'follow-duo' },
      { path: '/pages/mine/index', text: '我的', icon: 'mine', activeIcon: 'mine-fill' },
    ],
  },
  methods: {
    onTap(e: WechatMiniprogram.TouchEvent) {
      const index = Number(e.currentTarget.dataset.index)
      const item = this.data.list[index]
      if (!item || index === this.data.selected) return
      wx.switchTab({ url: item.path })
    },
  },
})
