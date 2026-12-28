// 全站唯一的接口出口：拼地址、带令牌和请求 ID、解统一信封、处理 401 重新登录与泡泡不足。
// 规格见 docs/specs/0001-miniprogram-foundation.md 第 2 节。
// 登录、充值等能力由上层通过 configureRequest 注入，这里不依赖任何业务代码。

import { apiBase } from '../config/env'
import { ApiError, isApiError } from './errors'

export type Method = 'GET' | 'POST' | 'PUT' | 'DELETE'
export type Query = Record<string, string | number | boolean | null | undefined>

export interface RequestOptions {
  method?: Method
  query?: Query
  body?: unknown
  /** 默认 true：等登录完成并带上令牌 */
  auth?: boolean
  /** 超时毫秒，默认 10000 */
  timeout?: number
  /** 页面卸载时取消（只对 GET 生效，写操作不取消） */
  scope?: RequestScope
  /** 默认 true：泡泡不足时走全局充值流程，充值成功后自动重发 */
  chargeable?: boolean
}

export interface RequestHooks {
  /** 返回可用的令牌（没有就先登录） */
  getToken?: () => Promise<string>
  /** 令牌被后端拒绝后重新登录；并发调用时只登录一次由实现方保证 */
  /** 令牌被拒绝时重新登录；staleToken 是被拒绝的那个令牌（别的请求已经换过新令牌时不用再登录） */
  relogin?: (staleToken?: string) => Promise<void>
  /** 泡泡不足：弹充值流程，返回 true 表示已到账、可以重发原请求 */
  onPaymentRequired?: (err: ApiError) => Promise<boolean>
}

export const DEFAULT_TIMEOUT = 10000
export const REQUEST_ID_HEADER = 'X-Request-ID'

let hooks: RequestHooks = {}

/** 注入登录、充值等能力（在 app.ts 启动时调用）。 */
export function configureRequest(h: RequestHooks): void {
  hooks = { ...hooks, ...h }
}

/** 页面级的请求范围：页面卸载时调用 dispose，取消还在进行的 GET。 */
export class RequestScope {
  private cancels = new Set<() => void>()
  private _disposed = false

  get disposed(): boolean {
    return this._disposed
  }

  /** 登记取消函数，返回注销函数。 */
  add(cancel: () => void): () => void {
    this.cancels.add(cancel)
    return () => this.cancels.delete(cancel)
  }

  dispose(): void {
    this._disposed = true
    const list = Array.from(this.cancels)
    this.cancels.clear()
    list.forEach((c) => c())
  }
}

interface RawResponse {
  status: number
  body: unknown
}

interface Sent {
  promise: Promise<RawResponse>
  abort: () => void
}

function send(url: string, method: Method, body: unknown, header: Record<string, string>, timeout: number): Sent {
  let task: WechatMiniprogram.RequestTask | null = null
  const promise = new Promise<RawResponse>((resolve, reject) => {
    task = wx.request({
      url,
      method,
      data: body as WechatMiniprogram.IAnyObject | undefined,
      header,
      timeout,
      dataType: 'json',
      success: (res) => resolve({ status: res.statusCode, body: res.data }),
      fail: (err) => reject(/abort/i.test(err.errMsg) ? ApiError.aborted() : ApiError.network(err.errMsg)),
    })
  })
  return { promise, abort: () => task?.abort() }
}

// 进行中的 GET：相同地址和令牌的请求共用一次网络调用；所有等待方都取消后才真正中止
interface Inflight {
  promise: Promise<RawResponse>
  abort: () => void
  waiters: number
}
const inflight = new Map<string, Inflight>()

function sendShared(url: string, header: Record<string, string>, timeout: number, scope?: RequestScope): Promise<RawResponse> {
  const key = `${url}|${header.Authorization ?? ''}`
  let entry = inflight.get(key)
  if (!entry) {
    const sent = send(url, 'GET', undefined, header, timeout)
    const created: Inflight = { promise: sent.promise, abort: sent.abort, waiters: 0 }
    const cleanup = () => {
      if (inflight.get(key) === created) inflight.delete(key)
    }
    created.promise.then(cleanup, cleanup)
    inflight.set(key, created)
    entry = created
  }
  const e = entry
  e.waiters++
  if (!scope) return e.promise

  return new Promise<RawResponse>((resolve, reject) => {
    let settled = false
    const release = scope.add(() => {
      if (settled) return
      settled = true
      e.waiters--
      if (e.waiters === 0) e.abort()
      reject(ApiError.aborted())
    })
    e.promise.then(
      (v) => {
        if (settled) return
        settled = true
        release()
        resolve(v)
      },
      (err: unknown) => {
        if (settled) return
        settled = true
        release()
        reject(err)
      },
    )
  })
}

/** 拼接地址和查询参数（跳过 null / undefined）。 */
export function buildUrl(base: string, path: string, query?: Query): string {
  const qs = Object.entries(query ?? {})
    .filter(([, v]) => v !== null && v !== undefined)
    .map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(String(v))}`)
    .join('&')
  return `${base}${path}${qs ? `?${qs}` : ''}`
}

function newRequestId(): string {
  let id = ''
  for (let i = 0; i < 16; i++) id += Math.floor(Math.random() * 16).toString(16)
  return id
}

interface Envelope {
  code?: unknown
  message?: unknown
  data?: unknown
}

// 成功返回 null；否则返回对应的错误
function toError(raw: RawResponse, requestId: string): ApiError | null {
  const env = (typeof raw.body === 'object' && raw.body !== null ? raw.body : {}) as Envelope
  const ok2xx = raw.status >= 200 && raw.status < 300
  if (ok2xx && env.code === 0) return null
  const code = typeof env.code === 'number' ? env.code : raw.status
  const message = typeof env.message === 'string' ? env.message : ''
  // 2xx 但 code≠0（或返回的不是信封）按服务端错误处理
  const status = ok2xx ? 500 : raw.status
  return new ApiError('http', status, code, message, env.data, requestId)
}

/**
 * 调用后端接口，返回信封里的 data。
 * 失败时抛出 ApiError；页面用 humanize(err) 得到给用户看的话。
 */
export async function request<T>(path: string, opts: RequestOptions = {}): Promise<T> {
  const method = opts.method ?? 'GET'
  const auth = opts.auth ?? true
  const timeout = opts.timeout ?? DEFAULT_TIMEOUT
  const url = buildUrl(apiBase(), path, opts.query)
  let relogged = false
  let recharged = false
  let networkRetried = false

  for (;;) {
    if (opts.scope?.disposed) throw ApiError.aborted()
    const requestId = newRequestId()
    const header: Record<string, string> = { [REQUEST_ID_HEADER]: requestId }
    let token = ''
    if (auth) {
      if (!hooks.getToken) throw new Error('request: 未配置登录（configureRequest.getToken）')
      token = await hooks.getToken()
      header.Authorization = `Bearer ${token}`
    }

    let raw: RawResponse
    try {
      raw = method === 'GET'
        ? await sendShared(url, header, timeout, opts.scope)
        : await send(url, method, opts.body, header, timeout).promise
    } catch (err) {
      // 只有很快失败（没连上）的 GET 自动重试一次；超时不重试，免得弱网下要等两倍时间才看到出错页。
      // 写操作不自动重试，避免重复提交
      if (isApiError(err) && err.kind === 'network' && !/timeout/i.test(err.message) && method === 'GET' && !networkRetried) {
        networkRetried = true
        continue
      }
      throw err
    }

    const err = toError(raw, requestId)
    if (!err) return (raw.body as Envelope).data as T

    if (err.status === 401 && auth && !relogged && hooks.relogin) {
      relogged = true
      await hooks.relogin(token)
      continue
    }
    if (err.status === 402 && (opts.chargeable ?? true) && !recharged && hooks.onPaymentRequired) {
      recharged = true
      if (await hooks.onPaymentRequired(err)) continue
    }
    throw err
  }
}

/**
 * 上传文件（multipart，字段名默认 file），返回信封里的 data。需要登录；401 时重新登录重发一次。
 */
export async function upload<T>(path: string, filePath: string, name = 'file'): Promise<T> {
  const url = buildUrl(apiBase(), path)
  let relogged = false
  for (;;) {
    if (!hooks.getToken) throw new Error('request: 未配置登录（configureRequest.getToken）')
    const requestId = newRequestId()
    const token = await hooks.getToken()
    const header = { [REQUEST_ID_HEADER]: requestId, Authorization: `Bearer ${token}` }
    const raw = await new Promise<RawResponse>((resolve, reject) => {
      wx.uploadFile({
        url,
        filePath,
        name,
        header,
        timeout: 60000,
        success: (res) => {
          let body: unknown = res.data
          try {
            body = JSON.parse(res.data)
          } catch {
            // 不是 JSON：按服务端错误处理
          }
          resolve({ status: res.statusCode, body })
        },
        fail: (err) => reject(ApiError.network(err.errMsg)),
      })
    })
    const err = toError(raw, requestId)
    if (!err) return (raw.body as Envelope).data as T
    if (err.status === 401 && !relogged && hooks.relogin) {
      relogged = true
      await hooks.relogin(token)
      continue
    }
    throw err
  }
}

/** 仅测试用：清空注入的能力和进行中的请求。 */
export function resetRequestForTest(): void {
  hooks = {}
  inflight.clear()
}
