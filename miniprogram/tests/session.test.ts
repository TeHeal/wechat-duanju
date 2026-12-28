import { beforeEach, describe, expect, it, vi } from 'vitest'
import { configureRequest, request, resetRequestForTest } from '../src/services/request'
import { clearSession, ensureToken, registerSessionCleanup, relogin, resetSessionForTest, restoreSession, session } from '../src/stores/session'
import { resetEnvForTest } from '../src/config/env'
import { fail, mockRequest, ok } from './wx-mock'

const user = { id: 'u1', nickname: '', avatarUrl: '', createdAt: '2026-01-01T00:00:00Z' }
const loginReply = (token: string) => ok({ token, expiresIn: 3 * 86400, user })
const DAY = 86400_000
const wxAny = () => (globalThis as unknown as { wx: Record<string, ReturnType<typeof vi.fn>> }).wx

beforeEach(() => {
  resetRequestForTest()
  resetEnvForTest()
  resetSessionForTest()
  configureRequest({ getToken: ensureToken, relogin })
})

describe('session', () => {
  it('没有令牌时先静默登录，并发请求只登录一次', async () => {
    const calls = mockRequest([loginReply('t1'), ok('a'), ok('b')])
    const [a, b] = await Promise.all([request('/x'), request('/y')])
    expect([a, b]).toEqual(['a', 'b'])
    expect(calls.filter((c) => c.url.endsWith('/auth/login'))).toHaveLength(1)
    expect(calls[0]!.data).toEqual({ code: 'code-1' })
    expect(calls[1]!.header.Authorization).toBe('Bearer t1')
    expect(session.get().user?.id).toBe('u1')
    expect(wxAny().setStorageSync).toHaveBeenCalled()
  })

  it('本地令牌有效时直接用，不再登录', async () => {
    session.set({ token: 'saved', expiresAt: Date.now() + 2 * DAY })
    const calls = mockRequest([ok(1)])
    await request('/x')
    expect(calls).toHaveLength(1)
    expect(calls[0]!.header.Authorization).toBe('Bearer saved')
  })

  it('令牌快过期（5 分钟内）时重新登录', async () => {
    session.set({ token: 'old', expiresAt: Date.now() + 60_000 })
    const calls = mockRequest([loginReply('new'), ok(1)])
    await request('/x')
    expect(calls[1]!.header.Authorization).toBe('Bearer new')
  })

  it('后端拒绝令牌（401）时重新登录并重发', async () => {
    session.set({ token: 'revoked', expiresAt: Date.now() + 2 * DAY })
    const calls = mockRequest([fail(401), loginReply('fresh'), ok('done')])
    expect(await request('/x')).toBe('done')
    expect(calls[2]!.header.Authorization).toBe('Bearer fresh')
  })

  it('令牌剩余不到 1 天：先用旧令牌，同时在后台续期', async () => {
    session.set({ token: 'aging', expiresAt: Date.now() + 3600_000 })
    // 续期的登录请求先发出（在取令牌时触发），业务请求用的仍是旧令牌
    const calls = mockRequest([loginReply('renewed'), ok(1)])
    await request('/x')
    expect(calls.find((c) => c.url.endsWith('/x'))!.header.Authorization).toBe('Bearer aging')
    await vi.waitFor(() => expect(session.get().token).toBe('renewed'))
  })

  it('401 时别的请求已经换了新令牌，就不再登录一次', async () => {
    session.set({ token: 'new', expiresAt: Date.now() + 2 * DAY })
    const calls = mockRequest([])
    await relogin('old')
    expect(calls).toHaveLength(0)
    expect(session.get().token).toBe('new')
  })

  it('启动时从本地恢复登录态', () => {
    wxAny().getStorageSync!.mockReturnValue({ token: 'persisted', expiresAt: 123, user })
    restoreSession()
    expect(session.get()).toMatchObject({ token: 'persisted', expiresAt: 123 })
  })

  it('清除登录态时执行各模块登记的清理', () => {
    const fn = vi.fn()
    registerSessionCleanup(fn)
    session.set({ token: 't' })
    clearSession()
    expect(fn).toHaveBeenCalledTimes(1)
    expect(session.get().token).toBe('')
    expect(wxAny().removeStorageSync).toHaveBeenCalled()
  })

  it('wx.login 失败时登录失败，下次可以重试', async () => {
    wxAny().login!.mockImplementationOnce((o: { fail?: (e: { errMsg: string }) => void }) => o.fail?.({ errMsg: 'login:fail' }))
    mockRequest([loginReply('t2'), ok(1)])
    await expect(ensureToken()).rejects.toThrow('login:fail')
    expect(await ensureToken()).toBe('t2')
  })
})
