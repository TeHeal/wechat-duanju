import { beforeEach, describe, expect, it, vi } from 'vitest'
import { configureRequest, request, RequestScope, resetRequestForTest } from '../src/services/request'
import { isApiError } from '../src/services/errors'
import { resetEnvForTest } from '../src/config/env'
import { fail, mockRequest, ok } from './wx-mock'

beforeEach(() => {
  resetRequestForTest()
  resetEnvForTest()
})

describe('request', () => {
  it('解信封、拼地址、带请求 ID，不需要登录时不带令牌', async () => {
    const calls = mockRequest([ok({ status: 'ok' })])
    const data = await request('/healthz', { auth: false, query: { a: 1, b: undefined, c: '中' } })
    expect(data).toEqual({ status: 'ok' })
    expect(calls[0]!.url).toBe('http://127.0.0.1:8088/api/v1/healthz?a=1&c=%E4%B8%AD')
    expect(calls[0]!.header['X-Request-ID']).toMatch(/^[0-9a-f]{16}$/)
    expect(calls[0]!.header.Authorization).toBeUndefined()
  })

  it('需要登录时先取令牌', async () => {
    configureRequest({ getToken: async () => 't1' })
    const calls = mockRequest([ok(1)])
    await request('/me')
    expect(calls[0]!.header.Authorization).toBe('Bearer t1')
  })

  it('业务错误抛出 ApiError，带后端的 message 和 data', async () => {
    mockRequest([fail(409, '这一集已经解锁过了', { x: 1 })])
    const err = await request('/x', { auth: false, method: 'POST' }).catch((e: unknown) => e)
    expect(isApiError(err)).toBe(true)
    expect(err).toMatchObject({ kind: 'http', status: 409, code: 409, message: '这一集已经解锁过了', data: { x: 1 } })
  })

  it('2xx 但 code 不为 0 按服务端错误处理', async () => {
    mockRequest([{ status: 200, body: '<html>' }])
    await expect(request('/x', { auth: false })).rejects.toMatchObject({ status: 500 })
  })

  it('401 时重新登录一次并重发', async () => {
    let token = 'old'
    const relogin = vi.fn(async () => { token = 'new' })
    configureRequest({ getToken: async () => token, relogin })
    const calls = mockRequest([fail(401), ok('done')])
    expect(await request('/me')).toBe('done')
    expect(relogin).toHaveBeenCalledTimes(1)
    expect(calls[1]!.header.Authorization).toBe('Bearer new')
  })

  it('重新登录后仍 401 不再循环', async () => {
    const relogin = vi.fn(async () => {})
    configureRequest({ getToken: async () => 't', relogin })
    mockRequest([fail(401), fail(401)])
    await expect(request('/me')).rejects.toMatchObject({ status: 401 })
    expect(relogin).toHaveBeenCalledTimes(1)
  })

  it('GET 没连上时自动重试一次', async () => {
    const calls = mockRequest([{ fail: 'request:fail errcode:-101 cronet_error_code:-101' }, ok(7)])
    expect(await request('/x', { auth: false })).toBe(7)
    expect(calls).toHaveLength(2)
  })

  it('GET 超时不重试（弱网下不让用户等两倍时间）', async () => {
    const calls = mockRequest([{ fail: 'request:fail timeout' }, ok(7)])
    await expect(request('/x', { auth: false })).rejects.toMatchObject({ kind: 'network' })
    expect(calls).toHaveLength(1)
  })

  it('写操作网络失败不重试', async () => {
    const calls = mockRequest([{ fail: 'request:fail timeout' }, ok(7)])
    await expect(request('/x', { auth: false, method: 'POST' })).rejects.toMatchObject({ kind: 'network' })
    expect(calls).toHaveLength(1)
  })

  it('相同的 GET 同时进行时只发一次', async () => {
    const calls = mockRequest([{ ...ok(3), hold: true }])
    const a = request('/same', { auth: false })
    const b = request('/same', { auth: false })
    await Promise.resolve()
    expect(calls).toHaveLength(1)
    calls[0]!.reply(ok(3))
    expect(await Promise.all([a, b])).toEqual([3, 3])
  })

  it('页面卸载取消 GET；共用请求时只有全部取消才中止网络', async () => {
    const calls = mockRequest([{ hold: true }])
    const s1 = new RequestScope()
    const s2 = new RequestScope()
    const a = request('/slow', { auth: false, scope: s1 }).catch((e: unknown) => e)
    const b = request('/slow', { auth: false, scope: s2 }).catch((e: unknown) => e)
    await Promise.resolve()
    s1.dispose()
    expect(await a).toMatchObject({ kind: 'aborted' })
    expect(calls[0]!.aborted).toBe(false)
    s2.dispose()
    expect(await b).toMatchObject({ kind: 'aborted' })
    expect(calls[0]!.aborted).toBe(true)
  })

  it('泡泡不足时走充值钩子，充值成功后重发', async () => {
    const onPaymentRequired = vi.fn(async () => true)
    configureRequest({ getToken: async () => 't', onPaymentRequired })
    mockRequest([fail(402, '泡泡不足', { need: 30 }), ok('unlocked')])
    expect(await request('/unlock', { method: 'POST' })).toBe('unlocked')
    expect(onPaymentRequired).toHaveBeenCalledTimes(1)
  })

  it('用户放弃充值时抛出原错误；chargeable=false 时不弹充值', async () => {
    const onPaymentRequired = vi.fn(async () => false)
    configureRequest({ getToken: async () => 't', onPaymentRequired })
    mockRequest([fail(402, '泡泡不足'), fail(402, '泡泡不足')])
    await expect(request('/unlock', { method: 'POST' })).rejects.toMatchObject({ status: 402 })
    await expect(request('/unlock', { method: 'POST', chargeable: false })).rejects.toMatchObject({ status: 402 })
    expect(onPaymentRequired).toHaveBeenCalledTimes(1)
  })
})
