// 登录接口。登录流程（何时登录、令牌保存）见 stores/session.ts。
import type { components } from '../../typings/api.gen'
import { request } from './request'

export type LoginResult = components['schemas']['Login']

/** 用 wx.login 的 code 换令牌。 */
export function loginWithCode(code: string): Promise<LoginResult> {
  return request<LoginResult>('/auth/login', { method: 'POST', auth: false, body: { code } })
}

/** wx.login 的 Promise 版本。 */
export function wxLogin(): Promise<string> {
  return new Promise((resolve, reject) => {
    wx.login({
      success: (res) => (res.code ? resolve(res.code) : reject(new Error('wx.login 没有返回 code'))),
      fail: (err) => reject(new Error(err.errMsg)),
    })
  })
}
