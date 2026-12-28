// 追剧 / 最近观看的一行：封面、剧名、看到第几集、进度条、「有更新」；点「继续看」接着上次的集播放。
// 只负责展示，点行和点按钮分别抛出 open（去详情）、play（接着看）事件，由页面处理。
Component({
  options: { virtualHost: true },
  properties: {
    item: { type: Object, value: {} },
  },
  methods: {
    onTap() {
      this.triggerEvent('open', { id: (this.data.item as { id?: string }).id })
    },
    onPlay() {
      const it = this.data.item as { id?: string; lastSerialNo?: number }
      this.triggerEvent('play', { id: it.id, no: it.lastSerialNo || 1 })
    },
  },
})
