// 追剧按钮：心形图标 + 文字，追剧时心形弹一下。点击触发 bind:toggle（由页面调接口并更新 following）。
// immersive：推荐页视频上使用（白色、带阴影）；否则用于浅色底部操作栏。
Component({
  properties: {
    following: { type: Boolean, value: false },
    immersive: { type: Boolean, value: false },
    size: { type: String, value: '48rpx' },
  },
  data: { pop: false },
  observers: {
    following(v: boolean) {
      if (!v) return
      this.setData({ pop: true })
      const self = this as unknown as { _t?: number }
      clearTimeout(self._t ?? 0)
      self._t = setTimeout(() => this.setData({ pop: false }), 400) as unknown as number
    },
  },
  lifetimes: {
    detached() {
      clearTimeout((this as unknown as { _t?: number })._t ?? 0)
    },
  },
  methods: {
    onTap() {
      this.triggerEvent('toggle', { following: this.data.following })
    },
  },
})
