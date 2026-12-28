// 泡泡明细：充值、解锁、赠送的流水，最新在前。
import { formatCoinDelta, formatDateTime } from '../../../utils/format'
import { toast } from '../../../utils/feedback'
import { RequestScope } from '../../../services/request'
import { PagedList, emptyPaged, prefixed } from '../../../services/paged-list'
import { listTxns } from '../../../services/wallet'
import type { WalletTxn } from '../../../services/wallet'

interface TxnView {
  id: string
  title: string
  time: string
  delta: string
  income: boolean
  icon: string
}

const ICON: Record<WalletTxn['kind'], string> = { recharge: 'wallet', unlock: 'lock', gift: 'bubble' }

function toView(t: WalletTxn): TxnView {
  return { id: t.id, title: t.title, time: formatDateTime(t.createdAt), delta: formatCoinDelta(t.coins), income: t.coins > 0, icon: ICON[t.kind] }
}

Page({
  scope: null as RequestScope | null,
  list: null as PagedList<TxnView> | null,
  data: {
    txns: emptyPaged<TxnView>(),
    status: 'loading',
  },
  onLoad() {
    this.scope = new RequestScope()
    this.list = new PagedList<TxnView>(
      async (cursor) => {
        const page = await listTxns(cursor, this.scope ?? undefined)
        return { items: page.items.map(toView), nextCursor: page.nextCursor }
      },
      (p) => this.setData(prefixed('txns', p)),
    )
    this.list.refresh()
  },
  onUnload() {
    this.scope?.dispose()
  },
  async onPullDownRefresh() {
    const err = await this.list?.refresh(true)
    wx.stopPullDownRefresh()
    if (err) toast(err.text)
  },
  onReachBottom() {
    this.list?.loadMore()
  },
  onRetry() {
    this.list?.retry()
  },
})
