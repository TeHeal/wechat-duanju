// 搜索框。readonly 时整块可点（触发 bind:press，用于跳转搜索页）；
// 否则可输入：bind:input（detail 为文字）、bind:confirm（detail 为文字）、bind:clear。
Component({
  options: { virtualHost: true },
  properties: {
    value: { type: String, value: '' },
    placeholder: { type: String, value: '搜索剧名' },
    readonly: { type: Boolean, value: false },
    focus: { type: Boolean, value: false },
  },
  methods: {
    onTap() {
      if (this.data.readonly) this.triggerEvent('press')
    },
    onInput(e: WechatMiniprogram.Input) {
      this.triggerEvent('input', e.detail.value)
    },
    onConfirm(e: WechatMiniprogram.InputConfirm) {
      this.triggerEvent('confirm', e.detail.value)
    },
    onClear() {
      this.triggerEvent('clear')
    },
  },
})
