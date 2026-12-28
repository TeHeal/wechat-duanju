// 页内分段切换。tabs 为 [{ key, label }]，active 为选中下标；切换时触发 bind:change，detail 为 { index, key }。
interface Tab {
  key: string
  label: string
}

Component({
  properties: {
    tabs: { type: Array, value: [] },
    active: { type: Number, value: 0 },
    immersive: { type: Boolean, value: false },
  },
  methods: {
    onTap(e: WechatMiniprogram.TouchEvent) {
      const index = Number(e.currentTarget.dataset.index)
      if (index === this.data.active) return
      const tab = (this.data.tabs as Tab[])[index]
      this.triggerEvent('change', { index, key: tab ? tab.key : '' })
    },
  },
})
