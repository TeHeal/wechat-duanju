// 选集：按 30 集分组切换，每集一个格子。免费集挂 ui-tag「免费」角标，其余显示弱化的锁（是否已解锁以后端返回为准）。
// 点击触发 bind:select，detail 为 { no }。current 为正在看的集（高亮）。
import { episodeRanges } from '../../../utils/drama'
import type { EpisodeRange } from '../../../utils/drama'

interface Ep {
  no: number
  free: boolean
}

Component({
  options: { virtualHost: true },
  properties: {
    episodes: { type: Array, value: [] },
    current: { type: Number, value: 0 },
  },
  data: { ranges: [] as EpisodeRange[], active: 0, shown: [] as Ep[] },
  observers: {
    episodes(eps: Ep[]) {
      const ranges = episodeRanges(eps.length)
      this.setData({ ranges, active: 0 })
      this.show(0)
    },
  },
  methods: {
    show(i: number) {
      const r = this.data.ranges[i]
      const eps = this.data.episodes as Ep[]
      this.setData({ active: i, shown: r ? eps.slice(r.start - 1, r.end) : [] })
    },
    onRange(e: WechatMiniprogram.TouchEvent) {
      this.show(Number(e.currentTarget.dataset.index))
    },
    onSelect(e: WechatMiniprogram.TouchEvent) {
      this.triggerEvent('select', { no: Number(e.currentTarget.dataset.no) })
    },
  },
})
