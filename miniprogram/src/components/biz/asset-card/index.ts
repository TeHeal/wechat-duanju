// 资产卡：theme 为 coin（泡泡余额）或 vip（会员状态）。整卡点击触发 bind:press；actionText 按钮点击触发 bind:action。
// 高度撑满父容器（并排放在 grid 里会自动拉齐）。
// size：m 用于「我的」并排小卡，l 用于充值页、会员页的头卡。
Component({
  options: { multipleSlots: true },
  properties: {
    theme: { type: String, value: 'coin' },
    size: { type: String, value: 'm' },
    icon: { type: String, value: '' },
    label: { type: String, value: '' },
    value: { type: String, value: '' },
    sub: { type: String, value: '' },
    badge: { type: String, value: '' },
    actionText: { type: String, value: '' },
    clickable: { type: Boolean, value: true }, // false：纯展示，没有按下缩放
  },
  methods: {
    onTap() {
      this.triggerEvent('press')
    },
    onAction() {
      this.triggerEvent('action')
    },
  },
})
