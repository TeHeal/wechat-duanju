// 空状态。固定结构：图标 + 现状一句（title）+ 下一步一句（hint）+ 最多一个按钮。
// 文案写"还没有追剧"，不要写"暂无数据"。点击按钮触发 bind:action。
Component({
  properties: {
    icon: { type: String, value: 'empty' },
    title: { type: String, value: '' },
    hint: { type: String, value: '' },
    actionText: { type: String, value: '' },
    actionType: { type: String, value: 'secondary' },
    compact: { type: Boolean, value: false },
    immersive: { type: Boolean, value: false },
  },
  methods: {
    onAction() {
      this.triggerEvent('action')
    },
  },
})
