// 说明条目：充值、会员等页面底部的规则说明。items 为字符串数组。
Component({
  options: { virtualHost: true },
  properties: {
    title: { type: String, value: '说明' },
    items: { type: Array, value: [] },
  },
})
