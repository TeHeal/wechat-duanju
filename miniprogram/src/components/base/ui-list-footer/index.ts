// 列表底部：state 为 idle / loading / error / end（与 PagedList 的 footer 对应）。翻页失败点击触发 bind:retry。
Component({
  properties: {
    state: { type: String, value: 'idle' },
    endText: { type: String, value: '已经到底了' },
    immersive: { type: Boolean, value: false },
  },
  methods: {
    onRetry() {
      this.triggerEvent('retry')
    },
  },
})
