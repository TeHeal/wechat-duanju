// 加载转圈：默认等 300ms 才出现，快速完成的请求不会闪一下。
// 颜色默认是辅助文字色；inherit 时跟随外层文字颜色（按钮里用）。
Component({
  options: { virtualHost: true },
  properties: {
    inherit: { type: Boolean, value: false },
    size: { type: String, value: 'm' }, // s / m / l
    delay: { type: Number, value: 300 },
  },
  data: { visible: false },
  lifetimes: {
    attached() {
      const delay = this.data.delay
      if (delay <= 0) {
        this.setData({ visible: true })
        return
      }
      const timer = setTimeout(() => this.setData({ visible: true }), delay)
      ;(this as unknown as { _timer: number })._timer = timer as unknown as number
    },
    detached() {
      clearTimeout((this as unknown as { _timer?: number })._timer ?? 0)
    },
  },
})
