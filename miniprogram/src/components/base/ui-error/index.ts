// 错误状态：传入 humanize(err) 的结果；可重试时显示"重试"，点击触发 bind:retry。
Component({
  properties: {
    error: { type: Object, value: {} },
    compact: { type: Boolean, value: false },
    immersive: { type: Boolean, value: false },
  },
  methods: {
    onRetry() {
      this.triggerEvent('retry')
    },
  },
})
