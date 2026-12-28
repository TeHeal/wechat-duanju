import { beforeEach, describe, expect, it, vi } from 'vitest'
import { configureRequest, resetRequestForTest } from '../src/services/request'
import { resetEnvForTest } from '../src/config/env'
import { buyMember } from '../src/services/member'
import { formatDate, formatPerDay } from '../src/utils/format'
import { fail, mockRequest, ok } from './wx-mock'

type WxPay = { requestVirtualPayment?: ReturnType<typeof vi.fn> }
const g = globalThis as unknown as { wx: WxPay }
const order = { outTradeNo: 'm1', mode: 'short_series_goods', signData: '{}', paySig: 'p', signature: 's', devPay: false }
const active = { active: true, expireAt: 1_800_000_000 }

beforeEach(() => {
  resetRequestForTest()
  resetEnvForTest()
  configureRequest({ getToken: async () => 't' })
  delete g.wx.requestVirtualPayment
})

const paths = (calls: { method: string; url: string }[]) => calls.map((c) => `${c.method} ${c.url.replace(/^.*\/api\/v1/, '')}`)

describe('member', () => {
  it('开发桩：下单后直接确认，不调微信支付', async () => {
    g.wx.requestVirtualPayment = vi.fn()
    const calls = mockRequest([ok({ ...order, devPay: true }), ok(active)])
    await expect(buyMember('vip_30d', 0)).resolves.toEqual(active)
    expect(paths(calls)).toEqual(['POST /member/orders', 'POST /member/orders/m1/confirm'])
    expect(calls[0]!.data).toEqual({ planId: 'vip_30d' })
    expect(g.wx.requestVirtualPayment).not.toHaveBeenCalled()
  })

  it('真实支付：道具直购后确认，409 时重试', async () => {
    g.wx.requestVirtualPayment = vi.fn((o: { success: () => void }) => o.success())
    const calls = mockRequest([ok(order), fail(409, '支付结果确认中'), fail(409), ok(active)])
    await expect(buyMember('vip_30d', 0)).resolves.toEqual(active)
    expect(paths(calls).slice(1)).toEqual(Array(3).fill('POST /member/orders/m1/confirm'))
    expect(g.wx.requestVirtualPayment.mock.calls[0]![0]).toMatchObject({ mode: 'short_series_goods' })
  })

  it('其他错误不重试', async () => {
    g.wx.requestVirtualPayment = vi.fn((o: { success: () => void }) => o.success())
    const calls = mockRequest([ok(order), fail(404, '订单不存在')])
    await expect(buyMember('vip_30d', 0)).rejects.toMatchObject({ status: 404 })
    expect(calls).toHaveLength(2)
  })

  it('每天价格向上取到分、日期格式', () => {
    expect(formatPerDay(3990, 30)).toBe('1.33')
    expect(formatPerDay(29900, 365)).toBe('0.82')
    expect(formatPerDay(1990, 7)).toBe('2.85')
    expect(formatDate(new Date(2027, 0, 5).getTime() / 1000)).toBe('2027-01-05')
  })
})
