// 泡泡钱包接口：余额、充值档位、充值（虚拟支付）、流水、泡泡解锁。规格见 docs/specs/0005-wallet-and-recharge.md。
// 支付签名全部由后端生成，前端只转交给 wx.requestVirtualPayment。
import type { components } from '../../typings/api.gen'
import { request } from './request'
import type { RequestScope } from './request'
import type { EpisodeAccess } from './play'

export type Wallet = components['schemas']['Wallet']
export type RechargePack = components['schemas']['RechargePack']
export type Recharge = components['schemas']['Recharge']
export type WalletTxn = components['schemas']['WalletTxn']
export type WalletTxnPage = components['schemas']['WalletTxnPage']

export function getWallet(scope?: RequestScope): Promise<Wallet> {
  return request<Wallet>('/wallet', { scope })
}

export async function listPacks(scope?: RequestScope): Promise<RechargePack[]> {
  const r = await request<components['schemas']['RechargePacks']>('/wallet/packs', { scope })
  return r.items
}

export function listTxns(cursor: string | null, scope?: RequestScope): Promise<WalletTxnPage> {
  return request<WalletTxnPage>('/wallet/txns', { query: { cursor: cursor || undefined }, scope })
}

/** 泡泡解锁一集。余额不足时抛出 status=402 的 ApiError。 */
export function unlockEpisode(id: string, no: number): Promise<EpisodeAccess> {
  return request<EpisodeAccess>(`/dramas/${encodeURIComponent(id)}/episodes/${no}/unlock`, { method: 'POST' })
}

/** 用户主动取消支付（不提示错误）。 */
export class PayCancelled extends Error {
  readonly isPayCancelled = true
  constructor() {
    super('cancelled')
    Object.setPrototypeOf(this, PayCancelled.prototype)
  }
}

export function isPayCancelled(err: unknown): boolean {
  return typeof err === 'object' && err !== null && (err as { isPayCancelled?: unknown }).isPayCancelled === true
}

/** 支付失败：errCode 为微信返回的错误码（-1 失败、-4 风控……）。 */
export class PayFailed extends Error {
  readonly errCode: number
  constructor(errCode: number, msg: string) {
    super(msg)
    Object.setPrototypeOf(this, PayFailed.prototype)
    this.errCode = errCode
  }
}

interface VirtualPaymentFail {
  errMsg?: string
  errCode?: number
}

/** wx.requestVirtualPayment 不支持 Promise 风格，这里包一层。 */
export function requestVirtualPayment(r: Recharge): Promise<void> {
  return new Promise((resolve, reject) => {
    const wxAny = wx as unknown as { requestVirtualPayment?: (o: Record<string, unknown>) => void }
    if (typeof wxAny.requestVirtualPayment !== 'function') {
      reject(new PayFailed(-1, '当前微信版本不支持支付，请升级微信'))
      return
    }
    wxAny.requestVirtualPayment({
      mode: r.mode,
      signData: r.signData,
      paySig: r.paySig,
      signature: r.signature,
      success: () => resolve(),
      fail: (e: VirtualPaymentFail) => {
        if (e.errCode === -2) reject(new PayCancelled())
        else reject(new PayFailed(e.errCode ?? -1, e.errMsg ?? 'requestVirtualPayment:fail'))
      },
    })
  })
}

/**
 * 充值一个档位：后端下单 → 调起微信支付（开发桩改调 dev-pay 直接到账）→ 返回最新余额。
 * 用户取消时抛出 PayCancelled。真实支付到账以微信推送为准，这里返回的余额可能还没变，调用方稍后再刷新。
 */
export async function recharge(packId: string): Promise<Wallet> {
  const r = await request<Recharge>('/wallet/recharge', { method: 'POST', body: { packId } })
  if (r.devPay) {
    return request<Wallet>(`/wallet/recharge/${encodeURIComponent(r.outTradeNo)}/dev-pay`, { method: 'POST' })
  }
  await requestVirtualPayment(r)
  return getWallet()
}
