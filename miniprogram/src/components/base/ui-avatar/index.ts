// 头像：没有图片时显示默认图标。ring 为 true 时带品牌渐变光环；editable 显示右下角编辑角标。
Component({
  options: { virtualHost: true },
  properties: {
    src: { type: String, value: '' },
    size: { type: String, value: '128rpx' },
    ring: { type: Boolean, value: false },
    editable: { type: Boolean, value: false },
  },
})
