// 会员页：会员卡（状态、到期日）、权益、套餐、开通。单次购买，到期不自动续费。
// 从播放器解锁面板进来（from=player）时，开通成功后自动返回播放器。规格见 docs/specs/0007-membership.md。
import { formatDate, formatPerDay, formatYuan } from '../../utils/format'
import { toast } from '../../utils/feedback'
import { RequestScope } from '../../services/request'
import { humanize, logError } from '../../services/errors'
import type { Humanized } from '../../services/errors'
import { PayFailed, isPayCancelled } from '../../services/wallet'
import { buyMember, listPlans } from '../../services/member'
import type { MemberPlan } from '../../services/member'
import { bindStore } from '../../stores/store'
import { member, refreshMember, setMember } from '../../stores/member'

interface PlanView {
  id: string
  name: string
  price: string
  perDay: string
  tag: string
}

const BACK_DELAY_MS = 900

function toView(p: MemberPlan): PlanView {
  return { id: p.id, name: p.name, price: formatYuan(p.priceFen), perDay: formatPerDay(p.priceFen, p.days), tag: p.tag }
}

Page({
  scope: null as RequestScope | null,
  unbind: null as (() => void) | null,
  fromPlayer: false,
  data: {
    active: false,
    expireText: '',
    loaded: false,
    plans: [] as PlanView[],
    selected: '',
    selectedPrice: '',
    loading: true,
    error: null as Humanized | null,
    // ui-state 的状态：loading / error / ready
    status: 'loading',
    notes: ['会员为单次购买，到期不会自动续费', '会员为虚拟商品，开通后不支持退款'],
    paying: false,
    benefits: [
      { icon: 'play', title: '全场免费看', desc: '所有剧集直接播放' },
      { icon: 'bubble', title: '不花泡泡', desc: '付费集无需解锁' },
      { icon: 'clock', title: '随时随地', desc: '有效期内不限次数' },
    ],
  },
  onLoad(q: Record<string, string | undefined>) {
    this.fromPlayer = q.from === 'player'
    this.scope = new RequestScope()
    this.unbind = bindStore(this, member, (s) => ({
      active: s.active,
      loaded: s.loaded,
      expireText: s.expireAt > 0 ? formatDate(s.expireAt) : '',
    }))
    this.load()
  },
  onUnload() {
    this.scope?.dispose()
    this.unbind?.()
  },
  async load() {
    this.setData({ loading: true, error: null, status: 'loading' })
    try {
      const [plans] = await Promise.all([listPlans(this.scope ?? undefined), refreshMember(this.scope ?? undefined)])
      this.setData({ plans: plans.map(toView), loading: false, status: 'ready' })
      const def = plans.find((p) => p.tag === '热门') ?? plans[0]
      if (def) this.select(def.id)
    } catch (err) {
      logError('member.load', err)
      this.setData({ loading: false, error: humanize(err), status: 'error' })
    }
  },
  select(id: string) {
    const p = this.data.plans.find((x) => x.id === id)
    if (p) this.setData({ selected: id, selectedPrice: p.price })
  },
  onPick(e: WechatMiniprogram.TouchEvent) {
    this.select(String(e.currentTarget.dataset.id ?? ''))
  },
  async onBuy() {
    if (this.data.paying || !this.data.selected) return
    this.setData({ paying: true })
    try {
      const renew = this.data.active
      setMember(await buyMember(this.data.selected))
      toast(renew ? '续费成功' : '开通成功，全场剧免费看', 'success')
      if (this.fromPlayer) setTimeout(() => wx.navigateBack({ fail: () => undefined }), BACK_DELAY_MS)
    } catch (err) {
      if (!isPayCancelled(err)) {
        logError('member.buy', err)
        toast(err instanceof PayFailed ? '支付没有成功，请稍后再试' : humanize(err).text)
      }
    } finally {
      this.setData({ paying: false })
    }
  },
  onRetry() {
    this.load()
  },
})
