// 剧卡片（竖版海报）：封面 + 角标 + 热度 + 剧名 + 集数。点击进入详情。drama 为 utils/drama 的 CardView。
import { openDrama } from '../../../utils/nav'

Component({
  options: { virtualHost: true },
  properties: {
    drama: { type: Object, value: {} },
  },
  methods: {
    onTap() {
      const id = (this.data.drama as { id?: string }).id
      if (id) openDrama(id)
    },
  },
})
