// 剧目详情：封面信息、简介、选集、追剧/分享/播放。播放走官方播放器插件（player/）；看过的剧主按钮是「继续看第 N 集」。
import { toast } from '../../../utils/feedback'
import { categoryName, toCardView } from '../../../utils/drama'
import type { CardView } from '../../../utils/drama'
import { RequestScope } from '../../../services/request'
import { humanize, logError, toastError } from '../../../services/errors'
import { openPlayer } from '../../../player/player'
import type { Humanized } from '../../../services/errors'
import { getDrama } from '../../../services/drama'
import { getRelation, setFollow } from '../../../services/follow'
import type { DramaDetail } from '../../../services/drama'

// metaText / heatLabel 是头图 drama-hero 要显示的整句文字
type View = CardView & Omit<DramaDetail, keyof CardView> & { categoryName: string; metaText: string; heatLabel: string }

Page({
  scope: null as RequestScope | null,
  id: '',
  data: {
    drama: null as View | null,
    loading: true,
    error: null as Humanized | null,
    expanded: false,
    solidNav: false,
    following: false,
    lastSerialNo: 0,
    followBusy: false,
  },
  onLoad(q: Record<string, string | undefined>) {
    this.scope = new RequestScope()
    this.id = decodeURIComponent(q.id ?? '')
    this.load()
  },
  onUnload() {
    this.scope?.dispose()
  },
  onShow() {
    // 从播放器回来时刷新"看到第几集"（首次进入由 load 负责）
    if (this.data.drama) this.loadRelation()
  },
  async loadRelation() {
    try {
      const r = await getRelation(this.id, this.scope ?? undefined)
      this.setData({ following: r.following, lastSerialNo: r.lastSerialNo })
    } catch (err) {
      logError('detail.relation', err) // 关系取不到不影响看剧
    }
  },
  async load() {
    this.setData({ loading: true, error: null })
    void this.loadRelation() // 和详情并发取，不用等详情回来再串行请求
    try {
      const d = await getDrama(this.id, this.scope ?? undefined)
      const card = toCardView(d)
      const cat = categoryName(d.category)
      const drama: View = {
        ...d,
        ...card,
        categoryName: cat,
        metaText: cat ? `${card.episodesText} · ${cat}` : card.episodesText,
        heatLabel: card.heatText ? `${card.heatText}热度` : '',
      }
      this.setData({ drama, loading: false })
    } catch (err) {
      logError('detail.load', err)
      const h = humanize(err)
      if (h.kind !== 'aborted') this.setData({ error: h, loading: false })
    }
  },
  onPageScroll(e: WechatMiniprogram.Page.IPageScrollOption) {
    const solid = e.scrollTop > 80
    if (solid !== this.data.solidNav) this.setData({ solidNav: solid })
  },
  toggleDesc() {
    this.setData({ expanded: !this.data.expanded })
  },
  onEpisode(e: WechatMiniprogram.CustomEvent<{ no: number }>) {
    this.play(e.detail.no)
  },
  onPlay() {
    this.play(this.data.lastSerialNo || 1)
  },
  opening: false,
  async play(no: number) {
    if (this.opening) return // 防连点
    this.opening = true
    try {
      await openPlayer(this.id, no)
    } catch (err) {
      toastError(err, 'detail.play')
    } finally {
      this.opening = false
    }
  },
  async onFollow() {
    if (this.data.followBusy) return
    const on = !this.data.following
    this.setData({ following: on, followBusy: true }) // 先变，失败再改回
    try {
      const r = await setFollow(this.id, on)
      this.setData({ following: r.following })
      toast(r.following ? '已加入追剧，更新了会在「追剧」里提醒你' : '已取消追剧')
    } catch (err) {
      this.setData({ following: !on })
      toastError(err, 'detail.follow')
    } finally {
      this.setData({ followBusy: false })
    }
  },
  onShareAppMessage() {
    const d = this.data.drama
    return { title: d ? `《${d.title}》太上头了，一起追！` : '好剧推荐', path: `/packages/drama/detail/index?id=${encodeURIComponent(this.id)}`, imageUrl: d?.coverUrl }
  },
})
