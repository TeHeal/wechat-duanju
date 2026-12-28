// 区块标题：标题 + 说明 + 右侧操作。右侧可以用 actionText（点击触发 bind:action），也可以放插槽 slot="action"。
Component({
  options: { multipleSlots: true },
  properties: {
    title: { type: String, value: '' },
    hint: { type: String, value: '' },
    actionText: { type: String, value: '' },
    actionIcon: { type: String, value: 'chevron-right' },
  },
  methods: {
    onAction() {
      this.triggerEvent('action')
    },
  },
})
