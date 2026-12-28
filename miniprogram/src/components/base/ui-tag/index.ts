// 小标签：剧集状态、套餐角标、搜索热度等。内容写在插槽里。
// tone：primary / accent / coin / vip / free / new / hot / finished / locked / neutral
// variant：soft 浅底（默认）/ solid 实底 / glass 图片上的半透明 / gradient 品牌渐变
Component({
  options: { virtualHost: true },
  properties: {
    tone: { type: String, value: 'primary' },
    variant: { type: String, value: 'soft' },
    size: { type: String, value: 's' }, // s / m
    icon: { type: String, value: '' },
  },
})
