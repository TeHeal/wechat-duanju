// 底部固定操作栏：玻璃底、适配安全区；按钮写在插槽里。
// placeholder 为 true 时在原位置留出同样高度，页面内容不会被挡住。
Component({
  options: { virtualHost: true },
  properties: {
    placeholder: { type: Boolean, value: true },
  },
})
