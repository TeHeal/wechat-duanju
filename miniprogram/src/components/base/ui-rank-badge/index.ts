// 名次：前三名用渐变数字，其余灰色。
Component({
  options: { virtualHost: true },
  properties: {
    rank: { type: Number, value: 0 },
    size: { type: String, value: 'm' }, // m 列表 / l 封面角
  },
})
