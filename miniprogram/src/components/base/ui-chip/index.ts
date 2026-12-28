// 可选胶囊：分类筛选、搜索历史。内容写在插槽里；点击触发 bind:press。
Component({
  properties: {
    active: { type: Boolean, value: false },
  },
  methods: {
    onTap() {
      this.triggerEvent('press')
    },
  },
})
