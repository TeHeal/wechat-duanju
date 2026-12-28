// 可选价格卡：会员套餐、充值档位。点击触发 bind:press（页面用 data-id 区分）。
// label 上方名称；prefix + value + unit 为主数字（如 ¥ 39.90、600 泡泡）；sub 为副说明；tag 为右上角角标。
// tone：primary（充值）/ vip（会员）决定选中态颜色。
Component({
  properties: {
    label: { type: String, value: '' },
    prefix: { type: String, value: '' },
    value: { type: String, value: '' },
    unit: { type: String, value: '' },
    sub: { type: String, value: '' },
    tag: { type: String, value: '' },
    selected: { type: Boolean, value: false },
    tone: { type: String, value: 'primary' },
  },
  methods: {
    onTap() {
      this.triggerEvent('press')
    },
  },
})
