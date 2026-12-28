// 页面状态三合一：status 为 loading / error / empty 时显示对应状态，ready 时显示插槽内容。
// loading 时有 skeleton 就显示骨架屏（rows / cards / detail），否则显示转圈。
// 错误点"重试"触发 bind:retry；空状态按钮触发 bind:action。
// 分页列表传 status="{{list.status}}" error="{{list.error}}"（PagedList 已算好），不要把整个列表传进来。

Component({
  options: { virtualHost: true },
  properties: {
    status: { type: String, value: 'ready' },
    error: { type: Object, value: {} },
    skeleton: { type: String, value: '' },
    skeletonCount: { type: Number, value: 4 },
    skeletonColumns: { type: Number, value: 2 },
    emptyIcon: { type: String, value: 'empty' },
    emptyTitle: { type: String, value: '' },
    emptyHint: { type: String, value: '' },
    emptyActionText: { type: String, value: '' },
    compact: { type: Boolean, value: false },
    immersive: { type: Boolean, value: false },
  },
  data: { cur: 'ready', err: {} as unknown },
  observers: {
    'status, error'(status: string, error: unknown) {
      this.setData({ cur: status, err: error || {} })
    },
  },
  methods: {
    onRetry() {
      this.triggerEvent('retry')
    },
    onAction() {
      this.triggerEvent('action')
    },
  },
})
