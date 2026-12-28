// 列表行：图标 + 标题（可带第二行说明 desc）+ 右侧说明 value 或插槽 + 箭头。点击触发 bind:press。
// clickable 为 false 时没有按下态（例如流水记录）。
// iconTone：图标放在圆角浅底里（primary / accent / coin / vip / neutral），不设则只显示图标。
Component({
  properties: {
    icon: { type: String, value: '' },
    iconTone: { type: String, value: '' },
    title: { type: String, value: '' },
    desc: { type: String, value: '' },
    value: { type: String, value: '' },
    arrow: { type: Boolean, value: true },
    clickable: { type: Boolean, value: true }, // false：只展示的行，没有按下态
  },
  methods: {
    onTap() {
      this.triggerEvent('press')
    },
  },
})
