// 会员接口：状态、套餐、购买（道具直购）。规格见 docs/specs/0007-membership.md。
import type { components } from '../../typings/api.gen'
import { request } from './request'
import type { RequestScope } from './request'
import { isApiError } from './errors'
import { requestVirtualPayment } from './wallet'
import type { Recharge } from './wallet'

export type Membership = components['schemas']['Membership']
export type MemberPlan = components['schemas']['MemberPlan']

/** 支付成功后确认开通：微信侧可能稍晚才查到已付款（409），隔一会儿重试。 */
const CONFIRM_RETRIES = 5
const CONFIRM_INTERVAL_MS = 1500

export function getMembership(scope?: RequestScope): Promise<Membership> {
  return request<Membership>('/member', { scope })
}

export async function listPlans(scope?: RequestScope): Promise<MemberPlan[]> {
  const r = await request<components['schemas']['MemberPlans']>('/member/plans', { scope })
  return r.items
}

function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms))
}

async function confirm(no: string, retries: number, interval: number): Promise<Membership> {
  for (let i = 0; ; i++) {
    try {
      return await request<Membership>(`/member/orders/${encodeURIComponent(no)}/confirm`, { method: 'POST' })
    } catch (err) {
      const retryable = isApiError(err) && (err.status === 409 || err.status === 503)
      if (!retryable || i >= retries) throw err
      await sleep(interval)
    }
  }
}

/**
 * 购买会员：下单 → 调起微信支付（开发桩跳过）→ 确认开通，返回最新会员状态。
 * 用户取消时抛出 PayCancelled。
 */
export async function buyMember(planId: string, interval = CONFIRM_INTERVAL_MS): Promise<Membership> {
  const r = await request<Recharge>('/member/orders', { method: 'POST', body: { planId } })
  if (!r.devPay) await requestVirtualPayment(r)
  return confirm(r.outTradeNo, CONFIRM_RETRIES, interval)
}
