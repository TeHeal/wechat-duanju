// 按钮。语气 type：primary 主操作（一屏最多一个）/ secondary / ghost / danger（收不回的操作）/ coin（泡泡相关）/ vip（会员）。
// loading 时宽度不变、不能重复点击；disabled 时点击会提示 disabledReason（告诉用户为什么不能点）。
// 需要整行宽度时设置 block 属性。点击事件是 bind:press（不是 tap，禁用时不会触发）。
Component({
  options: { virtualHost: true },
  properties: {
    type: { type: String, value: 'primary' },
    size: { type: String, value: 'm' }, // s / m / l
    block: { type: Boolean, value: false },
    loading: { type: Boolean, value: false },
    disabled: { type: Boolean, value: false },
    disabledReason: { type: String, value: '' },
    openType: { type: String, value: '' },
  },
  methods: {
    onTap() {
      if (this.data.loading) return
      if (this.data.disabled) {
        if (this.data.disabledReason) wx.showToast({ title: this.data.disabledReason, icon: 'none' })
        return
      }
      this.triggerEvent('press')
    },
    onChooseAvatar(e: WechatMiniprogram.CustomEvent) {
      this.triggerEvent('chooseavatar', e.detail)
    },
    onGetPhoneNumber(e: WechatMiniprogram.CustomEvent) {
      this.triggerEvent('getphonenumber', e.detail)
    },
    onContact(e: WechatMiniprogram.CustomEvent) {
      this.triggerEvent('contact', e.detail)
    },
  },
})
