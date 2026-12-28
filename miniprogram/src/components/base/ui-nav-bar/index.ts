// 自定义导航栏：自动适配状态栏和右上角胶囊按钮。页面 json 里需设置 "navigationStyle": "custom"。
// back 不传时：有上一页才显示返回。immersive 为深色沉浸页（白色文字）；transparent 为透明背景。
// placeholder 为 true 时自动占位，内容不会被导航栏挡住。
Component({
  options: { multipleSlots: true },
  properties: {
    title: { type: String, value: '' },
    align: { type: String, value: 'center' }, // center / left
    back: { type: null, value: null },
    immersive: { type: Boolean, value: false },
    transparent: { type: Boolean, value: false },
    placeholder: { type: Boolean, value: true },
  },
  data: { statusBar: 20, barHeight: 44, capsuleSpace: 96, showBack: false },
  lifetimes: {
    attached() {
      const win = wx.getWindowInfo()
      const statusBar = win.statusBarHeight || 20
      let barHeight = 44
      let capsuleSpace = 96
      try {
        const rect = wx.getMenuButtonBoundingClientRect()
        if (rect && rect.height) {
          barHeight = (rect.top - statusBar) * 2 + rect.height
          capsuleSpace = win.windowWidth - rect.left
        }
      } catch {
        // 取不到胶囊位置时用默认值
      }
      const back = this.data.back as boolean | null
      const showBack = back === null ? getCurrentPages().length > 1 : !!back
      this.setData({ statusBar, barHeight, capsuleSpace, showBack })
    },
  },
  methods: {
    onBack() {
      if (getCurrentPages().length > 1) wx.navigateBack()
      else wx.switchTab({ url: '/pages/theater/index' })
    },
  },
})
