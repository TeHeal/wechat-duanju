// 骨架屏：首屏加载时代替转圈。type：rows 列表行 / cards 卡片网格（columns 列）/ detail 详情头图。
Component({
  options: { virtualHost: true },
  properties: {
    type: { type: String, value: 'rows' },
    count: { type: Number, value: 4 },
    columns: { type: Number, value: 2 }, // cards 的列数，与实际网格一致，加载完不跳动
    immersive: { type: Boolean, value: false },
  },
  data: { items: [0, 1, 2, 3] },
  observers: {
    count(n: number) {
      this.setData({ items: Array.from({ length: Math.max(1, n) }, (_, i) => i) })
    },
  },
})
