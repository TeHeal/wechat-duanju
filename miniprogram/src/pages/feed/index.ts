// 推荐：全屏上下滑动刷剧（深色沉浸）。只有当前这一条渲染 <video>，其余显示封面，滑到倒数第 3 条时预取下一页。
// 点「看全集」直接进官方播放器，点右侧封面进详情。规格见 docs/specs/0003-dramas-and-feed.md。
import { syncTabBar } from '../../utils/tabbar'
import { toast } from '../../utils/feedback'
import { openDrama } from '../../utils/nav'
import { toCardView } from '../../utils/drama'
import type { CardView } from '../../utils/drama'
import { RequestScope } from '../../services/request'
import { PagedList, emptyPaged, prefixed } from '../../services/paged-list'
import { getFeed } from '../../services/drama'
import { setFollow } from '../../services/follow'
import { toastError } from '../../services/errors'
import { openPlayer } from '../../player/player'
import type { FeedClip } from '../../services/drama'

type Clip = Omit<FeedClip, 'drama'> & { drama: CardView }

const PREFETCH = 3

// Tab 页同一时间只该有一个实例；系统重启页面（reLaunch）时新实例的 onLoad 可能先于旧实例的 onUnload，
// 所以记下当前实例，旧实例卸载时不去动新实例的请求和列表。
let owner: unknown = null
let scope: RequestScope | null = null
let list: PagedList<Clip> | null = null
let visible = false
let opening = false
let progressAt = 0 // 上次更新进度条的时间：timeupdate 约 250ms 一次，整页 setData 太频繁会让滑动掉帧

Page({
  data: {
    current: 0,
    paused: false,
    progress: 0,
    feed: emptyPaged<Clip>(),
    followed: {} as Record<string, boolean>,
  },
  onLoad() {
    scope?.dispose()
    // eslint-disable-next-line @typescript-eslint/no-this-alias -- 只用来比较是不是同一个页面实例
    owner = this
    scope = new RequestScope()
    list = new PagedList<Clip>(
      async (cursor) => {
        const page = await getFeed(cursor, scope ?? undefined)
        return { items: page.items.map((c) => ({ ...c, drama: toCardView(c.drama) })), nextCursor: page.nextCursor }
      },
      (p) => this.setData(prefixed('feed', p)),
    )
    list.refresh()
  },
  onUnload() {
    if (owner !== this) return
    owner = null
    scope?.dispose()
    scope = null
    list = null
  },
  onShow() {
    visible = true
    syncTabBar(this, 0, true)
    if (!this.data.paused) this.video()?.play()
  },
  onHide() {
    visible = false
    this.video()?.pause()
  },
  video(): WechatMiniprogram.VideoContext | null {
    const clip = this.data.feed.items[this.data.current]
    return clip?.videoUrl ? wx.createVideoContext(`v-${clip.id}`, this) : null
  },
  onChange(e: WechatMiniprogram.SwiperChange) {
    const current = e.detail.current
    this.setData({ current, paused: false, progress: 0 })
    if (current >= this.data.feed.items.length - PREFETCH) list?.loadMore()
  },
  onVideoPlay() {
    // 页面已切走时，自动播放的视频立刻暂停（切 Tab 时 swiper 里的新视频可能刚好开始播）
    if (!visible) this.video()?.pause()
  },
  onTimeUpdate(e: WechatMiniprogram.VideoTimeUpdate) {
    const { currentTime, duration } = e.detail
    if (!duration) return
    const now = Date.now()
    if (now - progressAt < 600) return
    const progress = Math.round((currentTime / duration) * 1000) / 10
    if (Math.abs(progress - this.data.progress) >= 1) {
      progressAt = now
      this.setData({ progress })
    }
  },
  onTogglePlay() {
    const v = this.video()
    if (!v) return
    const paused = !this.data.paused
    if (paused) v.pause()
    else v.play()
    this.setData({ paused })
  },
  onDetail(e: WechatMiniprogram.TouchEvent) {
    openDrama(String(e.currentTarget.dataset.id))
  },
  /** 看全集：直接进播放器，从上次看到的集继续（第一次看从第 1 集开始） */
  async onWatch(e: WechatMiniprogram.TouchEvent) {
    if (opening) return
    opening = true
    this.video()?.pause()
    try {
      await openPlayer(String(e.currentTarget.dataset.id))
    } catch (err) {
      toastError(err, 'feed.watch')
      if (!this.data.paused) this.video()?.play()
    } finally {
      opening = false
    }
  },
  /** 追剧：本页只记点过的剧（推荐流接口不带追剧状态），加入和取消都是幂等的。
   *  由 follow-button 的 bind:toggle 触发，剧 id 取自组件标签上的 data-id */
  async onFollow(e: WechatMiniprogram.CustomEvent) {
    const id = String(e.currentTarget.dataset.id ?? '')
    if (!id) return
    const on = !this.data.followed[id]
    this.setData({ [`followed.${id}`]: on })
    try {
      const r = await setFollow(id, on)
      this.setData({ [`followed.${id}`]: r.following })
      toast(r.following ? '已加入追剧' : '已取消追剧')
    } catch (err) {
      this.setData({ [`followed.${id}`]: !on })
      toastError(err, 'feed.follow')
    }
  },
  onRetry() {
    list?.retry()
  },
  /** 空状态：去剧场挑剧 */
  onGoTheater() {
    wx.switchTab({ url: '/pages/theater/index' })
  },
  /** 阻止右侧操作区的点击冒泡到「暂停/播放」 */
  noop() {},
  onShareAppMessage(e: WechatMiniprogram.Page.IShareAppMessageOption) {
    const id = String((e.target as { dataset?: { id?: string } } | undefined)?.dataset?.id ?? '')
    const clip = this.data.feed.items.find((c) => c.drama.id === id) ?? this.data.feed.items[this.data.current]
    if (!clip) return { title: '好剧推荐' }
    return { title: `《${clip.drama.title}》太上头了，一起追！`, path: `/packages/drama/detail/index?id=${encodeURIComponent(clip.drama.id)}`, imageUrl: clip.posterUrl }
  },
})
