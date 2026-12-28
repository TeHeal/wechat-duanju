// 图片：固定比例占位（不跳动）→ 加载完淡入；失败显示占位图标。默认懒加载。
// ratio 写成 "3:4"（宽:高）；radius 为 none / s / m / l。可在默认插槽里放角标。
function padTop(ratio: string): string {
  const [w, h] = ratio.split(':').map(Number)
  if (!w || !h) return '100%'
  return `${((h / w) * 100).toFixed(3)}%`
}

Component({
  properties: {
    src: { type: String, value: '' },
    ratio: { type: String, value: '3:4' },
    mode: { type: String, value: 'aspectFill' },
    radius: { type: String, value: 'm' },
    lazy: { type: Boolean, value: true },
  },
  data: { loaded: false, failed: false, padTop: '133.333%' },
  observers: {
    src() {
      this.setData({ loaded: false, failed: false })
    },
    ratio(r: string) {
      this.setData({ padTop: padTop(r) })
    },
  },
  methods: {
    onLoad() {
      this.setData({ loaded: true })
    },
    onError() {
      this.setData({ failed: true })
    },
  },
})
