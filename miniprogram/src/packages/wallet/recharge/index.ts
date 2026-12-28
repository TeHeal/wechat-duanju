// 充值页：余额、档位、支付。从播放器解锁面板进来（from=player）时，充值成功后自动返回播放器。
// 签名参数由后端生成；开发桩模式下后端直接到账。规格见 docs/specs/0005-wallet-and-recharge.md。
import { formatCoins, formatYuan } from '../../../utils/format'
import { toast } from '../../../utils/feedback'
import { RequestScope } from '../../../services/request'
import { humanize, logError } from '../../../services/errors'
import type { Humanized } from '../../../services/errors'
import { PayFailed, isPayCancelled, listPacks, recharge } from '../../../services/wallet'
import type { RechargePack } from '../../../services/wallet'
import { bindStore } from '../../../stores/store'
import { refreshWallet, setWallet, wallet } from '../../../stores/wallet'

interface PackView {
  id: string
  coins: string
  price: string
  tag: string
}

const BACK_DELAY_MS = 900

// 充值说明；ratio 为 0（还没取到档位）时不显示兑换比例
function rechargeNotes(ratio: number): string[] {
  return [
    ratio ? `泡泡用于解锁付费剧集，1 元 = ${ratio} 泡泡` : '泡泡用于解锁付费剧集',
    '解锁后可反复观看，不限次数',
    '泡泡为虚拟商品，充值后不支持退款',
  ]
}

function toView(p: RechargePack): PackView {
  return { id: p.id, coins: formatCoins(p.coins), price: formatYuan(p.priceFen), tag: p.tag }
}

Page({
  scope: null as RequestScope | null,
  unbind: null as (() => void) | null,
  fromPlayer: false,
  data: {
    balance: '0',
    present: 0,
    loaded: false,
    packs: [] as PackView[],
    selected: '',
    selectedPrice: '',
    loading: true,
    error: null as Humanized | null,
    paying: false,
    ratio: 0,
    // ui-state 的状态：loading / error / ready
    status: 'loading',
    notes: rechargeNotes(0),
  },
  onLoad(q: Record<string, string | undefined>) {
    this.fromPlayer = q.from === 'player'
    this.scope = new RequestScope()
    this.unbind = bindStore(this, wallet, (s) => ({ balance: formatCoins(s.balance), present: s.presentBalance, loaded: s.loaded }))
    this.load()
  },
  onUnload() {
    this.scope?.dispose()
    this.unbind?.()
  },
  async load() {
    this.setData({ loading: true, error: null, status: 'loading' })
    try {
      const [packs] = await Promise.all([listPacks(this.scope ?? undefined), refreshWallet(this.scope ?? undefined)])
      const def = packs.find((p) => p.tag === '热门') ?? packs[0]
      const ratio = def ? Math.round((def.coins * 100) / def.priceFen) : 0
      this.setData({ packs: packs.map(toView), loading: false, status: 'ready', ratio, notes: rechargeNotes(ratio) })
      if (def) this.select(def.id)
    } catch (err) {
      logError('recharge.load', err)
      this.setData({ loading: false, error: humanize(err), status: 'error' })
    }
  },
  select(id: string) {
    const p = this.data.packs.find((x) => x.id === id)
    if (p) this.setData({ selected: id, selectedPrice: p.price })
  },
  onPick(e: WechatMiniprogram.TouchEvent) {
    this.select(String(e.currentTarget.dataset.id ?? ''))
  },
  async onPay() {
    if (this.data.paying || !this.data.selected) return
    this.setData({ paying: true })
    try {
      setWallet(await recharge(this.data.selected))
      toast('充值成功', 'success')
      if (this.fromPlayer) setTimeout(() => wx.navigateBack({ fail: () => undefined }), BACK_DELAY_MS)
    } catch (err) {
      if (!isPayCancelled(err)) {
        logError('recharge.pay', err)
        toast(err instanceof PayFailed ? '支付没有成功，请稍后再试' : humanize(err).text)
      }
    } finally {
      this.setData({ paying: false })
    }
  },
  openTxns() {
    wx.navigateTo({ url: '/packages/wallet/txns/index' })
  },
  onRetry() {
    this.load()
  },
})
