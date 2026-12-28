import { beforeEach, describe, expect, it, vi } from 'vitest'
import { configureRequest, resetRequestForTest } from '../src/services/request'
import { resetEnvForTest } from '../src/config/env'
import { PayFailed, isPayCancelled, recharge, requestVirtualPayment } from '../src/services/wallet'
import { formatCoinDelta, formatDateTime } from '../src/utils/format'
import { mockRequest, ok } from './wx-mock'

type WxPay = { requestVirtualPayment?: ReturnType<typeof vi.fn> }
const g = globalThis as unknown as { wx: WxPay }

const params = { outTradeNo: 'r1', mode: 'short_series_coin', signData: '{}', paySig: 'p', signature: 's', devPay: false }

beforeEach(() => {
  resetRequestForTest()
  resetEnvForTest()
  configureRequest({ getToken: async () => 't' })
  delete g.wx.requestVirtualPayment
})

describe('wallet', () => {
  it('开发桩：下单后调 dev-pay，不调微信支付', async () => {
    g.wx.requestVirtualPayment = vi.fn()
    const calls = mockRequest([ok({ ...params, devPay: true }), ok({ balance: 600, presentBalance: 0 })])
    await expect(recharge('p6')).resolves.toEqual({ balance: 600, presentBalance: 0 })
    expect(calls.map((c) => `${c.method} ${c.url.replace(/^.*\/api\/v1/, '')}`)).toEqual(['POST /wallet/recharge', 'POST /wallet/recharge/r1/dev-pay'])
    expect(calls[0]!.data).toEqual({ packId: 'p6' })
    expect(g.wx.requestVirtualPayment).not.toHaveBeenCalled()
  })

  it('真实支付：把后端签名原样交给微信，成功后取余额', async () => {
    g.wx.requestVirtualPayment = vi.fn((o: { success: () => void }) => o.success())
    mockRequest([ok(params), ok({ balance: 1800, presentBalance: 0 })])
    await expect(recharge('p18')).resolves.toMatchObject({ balance: 1800 })
    expect(g.wx.requestVirtualPayment.mock.calls[0]![0]).toMatchObject({ mode: 'short_series_coin', signData: '{}', paySig: 'p', signature: 's' })
  })

  it('用户取消与支付失败区分开', async () => {
    g.wx.requestVirtualPayment = vi.fn((o: { fail: (e: unknown) => void }) => o.fail({ errCode: -2, errMsg: 'cancel' }))
    expect(isPayCancelled(await requestVirtualPayment(params).catch((e: unknown) => e))).toBe(true)
    g.wx.requestVirtualPayment = vi.fn((o: { fail: (e: unknown) => void }) => o.fail({ errCode: -4, errMsg: 'risk' }))
    const err = await requestVirtualPayment(params).catch((e: unknown) => e)
    expect(err).toBeInstanceOf(PayFailed)
    expect(isPayCancelled(err)).toBe(false)
    delete g.wx.requestVirtualPayment
    await expect(requestVirtualPayment(params)).rejects.toBeInstanceOf(PayFailed)
  })

  it('流水格式化', () => {
    expect(formatCoinDelta(600)).toBe('+600')
    expect(formatCoinDelta(-1280)).toBe('-1,280')
    const t = new Date(2026, 11, 26, 9, 5).getTime() / 1000
    expect(formatDateTime(t, new Date(2026, 11, 31))).toBe('12-26 09:05')
    expect(formatDateTime(t, new Date(2027, 0, 1))).toBe('2026-12-26 09:05')
  })
})
