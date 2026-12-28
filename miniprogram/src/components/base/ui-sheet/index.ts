// 底部弹出面板。show 控制显示；用户点遮罩或关闭按钮时触发 bind:close，由页面把 show 设回 false。
// dismissible 为 false 时点遮罩不关闭（例如支付进行中）。
const ANIM_MS = 250

Component({
  properties: {
    show: { type: Boolean, value: false },
    title: { type: String, value: '' },
    closable: { type: Boolean, value: true },
    dismissible: { type: Boolean, value: true },
  },
  data: { mounted: false, active: false },
  observers: {
    show(v: boolean) {
      const self = this as unknown as { _timer?: number }
      clearTimeout(self._timer ?? 0)
      if (v) {
        this.setData({ mounted: true }, () => {
          self._timer = setTimeout(() => this.setData({ active: true }), 20) as unknown as number
        })
      } else if (this.data.mounted) {
        this.setData({ active: false })
        self._timer = setTimeout(() => this.setData({ mounted: false }), ANIM_MS) as unknown as number
      }
    },
  },
  lifetimes: {
    detached() {
      clearTimeout((this as unknown as { _timer?: number })._timer ?? 0)
    },
  },
  methods: {
    onMask() {
      if (this.data.dismissible) this.triggerEvent('close')
    },
    onClose() {
      this.triggerEvent('close')
    },
    noop() {},
  },
})
