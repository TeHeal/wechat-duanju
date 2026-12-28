// 测试辅助：模拟 wx.request 的响应队列。
import type { vi } from 'vitest'

export interface Reply {
  status?: number
  body?: unknown
  /** 设置后走 fail 回调，模拟网络错误 */
  fail?: string
  /** 不自动回复，由测试手动触发 */
  hold?: boolean
}

export interface Call {
  url: string
  method: string
  header: Record<string, string>
  data: unknown
  reply: (r: Reply) => void
  aborted: boolean
}

/** 按顺序用 replies 回复每次 wx.request；返回记录下来的调用。 */
export function mockRequest(replies: Reply[]): Call[] {
  const calls: Call[] = []
  const wxAny = (globalThis as unknown as { wx: { request: ReturnType<typeof vi.fn> } }).wx
  wxAny.request.mockImplementation((opts: WechatMiniprogram.RequestOption) => {
    const r = replies.shift() ?? { status: 200, body: { code: 0, message: 'ok', data: null } }
    const call: Call = {
      url: opts.url,
      method: opts.method ?? 'GET',
      header: (opts.header ?? {}) as Record<string, string>,
      data: opts.data,
      aborted: false,
      reply: (x: Reply) => {
        if (x.fail) opts.fail?.({ errMsg: x.fail } as never)
        else opts.success?.({ statusCode: x.status ?? 200, data: x.body, header: {}, cookies: [], profile: {} as never, errMsg: 'request:ok', exception: {} as never, useHttpDNS: false } as unknown as WechatMiniprogram.RequestSuccessCallbackResult)
      },
    }
    calls.push(call)
    if (!r.hold) void Promise.resolve().then(() => call.reply(r))
    return {
      abort: () => {
        call.aborted = true
        opts.fail?.({ errMsg: 'request:fail abort' } as never)
      },
    }
  })
  return calls
}

export const ok = (data: unknown): Reply => ({ status: 200, body: { code: 0, message: 'ok', data } })
export const fail = (status: number, message = '', data?: unknown): Reply => ({ status, body: { code: status, message, data } })
