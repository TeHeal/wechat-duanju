// 剧目头图：模糊封面做背景 + 遮罩 + 封面 + 标题、信息、标签。下方内容可放插槽。
// 用于剧详情页；tags 为字符串数组。
Component({
  properties: {
    cover: { type: String, value: '' },
    title: { type: String, value: '' },
    meta: { type: String, value: '' },
    heat: { type: String, value: '' },
    tags: { type: Array, value: [] },
  },
})
