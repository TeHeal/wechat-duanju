// 登录态：静默登录、令牌保存与过期、401 后重新登录（同一时间只登录一次）、退出时清理。
// 规格见 docs/specs/0002-login-and-user.md。

import { createStore } from './store'
import { loginWithCode, wxLogin } from '../services/auth'
import type { User } from '../services/user'

export interface SessionState {
  token: string
  /** 令牌到期时刻（毫秒）。按"收到时的本机时间 + 有效期"计算 */
  expiresAt: number
  user: User | null
}

const STORAGE_KEY = 'dj.session'
/** 提前 5 分钟视为过期，避免请求途中失效 */
const EARLY_MS = 5 * 60 * 1000
/** 剩余不到 1 天时在后台续期（重新静默登录）：隔几天再打开时不用先等登录，后端的 session_key 也一并刷新 */
const RENEW_MS = 24 * 60 * 60 * 1000

export const session = createStore<SessionState>({ token: '', expiresAt: 0, user: null })

let loggingIn: Promise<string> | null = null
const cleanups = new Set<() => void>()

function persist(): void {
  try {
    wx.setStorageSync(STORAGE_KEY, session.get())
  } catch (err) {
    console.warn('[session] 保存登录态失败', err)
  }
}

/** 启动时从本地恢复登录态（不发请求）。 */
export function restoreSession(): void {
  try {
    const saved = wx.getStorageSync(STORAGE_KEY) as Partial<SessionState> | ''
    if (saved && typeof saved === 'object' && saved.token) {
      session.set({ token: saved.token, expiresAt: Number(saved.expiresAt) || 0, user: saved.user ?? null })
    }
  } catch {
    // 本地存储读失败：当作未登录
  }
}

function tokenValid(now = Date.now()): boolean {
  const s = session.get()
  return !!s.token && s.expiresAt - EARLY_MS > now
}

/** 登录一次：wx.login → 后端换令牌。并发调用共用同一次登录。 */
export function login(): Promise<string> {
  if (loggingIn) return loggingIn
  loggingIn = (async () => {
    const code = await wxLogin()
    const r = await loginWithCode(code)
    session.set({ token: r.token, expiresAt: Date.now() + r.expiresIn * 1000, user: r.user })
    persist()
    return r.token
  })()
  const p = loggingIn
  p.then(() => { loggingIn = null }, () => { loggingIn = null })
  return p
}

/** 返回可用令牌：本地有效就直接用（快到期时顺便在后台续期），否则先登录。供请求层 getToken 使用。 */
export function ensureToken(): Promise<string> {
  if (!tokenValid()) return login()
  const s = session.get()
  if (!loggingIn && s.expiresAt - RENEW_MS <= Date.now()) {
    login().catch((err: unknown) => console.warn('[session] 后台续期失败，下次再试', err))
  }
  return Promise.resolve(s.token)
}

/** 令牌被后端拒绝：作废本地令牌并重新登录。供请求层 relogin 使用。
 *  staleToken 是被拒绝的令牌：如果别的请求已经重新登录、换了新令牌，就不用再登录一次。 */
export async function relogin(staleToken?: string): Promise<void> {
  if (staleToken && session.get().token !== staleToken && tokenValid()) return
  if (!loggingIn) session.set({ token: '', expiresAt: 0 })
  await login()
}

/** 更新当前用户资料（资料页保存后、拉取 /me 后调用）。 */
export function setUser(user: User): void {
  session.set({ user })
  persist()
}

/** 各模块登记退出登录时要清理的本地数据，返回注销函数。 */
export function registerSessionCleanup(fn: () => void): () => void {
  cleanups.add(fn)
  return () => cleanups.delete(fn)
}

/** 清除本地登录态和各模块数据（例如切换账号、注销）。 */
export function clearSession(): void {
  Array.from(cleanups).forEach((fn) => {
    try {
      fn()
    } catch (err) {
      console.warn('[session] 清理失败', err)
    }
  })
  session.reset()
  try {
    wx.removeStorageSync(STORAGE_KEY)
  } catch {
    // 忽略
  }
}

/** 仅测试用。 */
export function resetSessionForTest(): void {
  loggingIn = null
  cleanups.clear()
  session.reset()
}
