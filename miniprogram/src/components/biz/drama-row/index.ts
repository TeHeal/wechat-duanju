// 剧目横排：用于排行和搜索结果。rank > 0 时显示名次；parts 传入时按片段高亮剧名（搜索）。
import { openDrama } from '../../../utils/nav'

Component({
  options: { virtualHost: true },
  properties: {
    drama: { type: Object, value: {} },
    rank: { type: Number, value: 0 },
    parts: { type: Array, value: [] },
  },
  methods: {
    onTap() {
      const id = (this.data.drama as { id?: string }).id
      if (id) openDrama(id)
    },
  },
})
