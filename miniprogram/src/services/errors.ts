// 接口错误类型，以及把错误转成给用户看的话。
// 规则：技术信息（地址、英文错误码、堆栈）绝不显示给用户，只打到控制台。

export type ErrorKind = 'network' | 'aborted' | 'http'

/** 接口错误。status 为 HTTP 状态码；网络错误和取消时为 0。 */
export class ApiError extends Error {
  readonly isApiError = true
  readonly kind: ErrorKind
  readonly status: number
  readonly code: number
  readonly data: unknown
  readonly requestId: string

  constructor(kind: ErrorKind, status: number, code: number, message: string, data?: unknown, requestId = '') {
    super(message)
    // 编译到 ES5 时继承内置 Error 会丢失原型，这里手动修正
    Object.setPrototypeOf(this, ApiError.prototype)
    this.name = 'ApiError'
    this.kind = kind
    this.status = status
    this.code = code
    this.data = data
    this.requestId = requestId
  }

  static network(detail: string): ApiError {
    return new ApiError('network', 0, 0, detail)
  }

  static aborted(): ApiError {
    return new ApiError('aborted', 0, 0, 'aborted')
  }
}

/** 判断是否接口错误（不依赖 instanceof，编译降级后也可靠）。 */
export function isApiError(err: unknown): err is ApiError {
  return typeof err === 'object' && err !== null && (err as { isApiError?: unknown }).isApiError === true
}

export type HumanKind = 'network' | 'correctable' | 'fault' | 'aborted'

export interface Humanized {
  kind: HumanKind
  /** 给用户看的一句话 */
  text: string
  /** 是否值得提供"重试" */
  retryable: boolean
}

const TEXT = {
  network: '网络不太好，请检查网络后重试',
  fault: '服务开小差了，请稍后再试',
  unauthorized: '登录状态失效，请稍后重试',
  tooMany: '操作太频繁，请稍后再试',
  correctable: '操作没有成功，请稍后再试',
} as const

// 后端返回的 message 若像技术信息（英文错误码、空），不直接显示
function looksTechnical(msg: string): boolean {
  return msg.trim() === '' || /ERR_|Error|error|exception|\bat\b|https?:\/\//.test(msg) || /^[\x20-\x7e]+$/.test(msg)
}

/** 把任意错误转成给用户看的话。 */
export function humanize(err: unknown): Humanized {
  if (!isApiError(err)) {
    return { kind: 'fault', text: TEXT.fault, retryable: true }
  }
  if (err.kind === 'aborted') return { kind: 'aborted', text: '', retryable: false }
  if (err.kind === 'network') return { kind: 'network', text: TEXT.network, retryable: true }
  if (err.status >= 500 || err.status < 400) {
    return { kind: 'fault', text: TEXT.fault, retryable: true }
  }
  if (err.status === 401) return { kind: 'correctable', text: TEXT.unauthorized, retryable: true }
  if (err.status === 429) return { kind: 'correctable', text: TEXT.tooMany, retryable: true }
  const text = looksTechnical(err.message) ? TEXT.correctable : err.message
  return { kind: 'correctable', text, retryable: false }
}

/** 记录错误细节到控制台（带请求 ID，便于对照后端日志）。 */
export function logError(where: string, err: unknown): void {
  if (isApiError(err) && err.kind === 'aborted') return
  if (isApiError(err)) {
    console.warn(`[${where}] ${err.kind} status=${err.status} code=${err.code} requestId=${err.requestId}: ${err.message}`)
  } else {
    console.error(`[${where}]`, err)
  }
}

/** 出错时给用户一个轻提示（取消的请求不提示）。 */
export function toastError(err: unknown, where = 'toastError'): void {
  logError(where, err)
  const h = humanize(err)
  if (h.text) wx.showToast({ title: h.text, icon: 'none', duration: 2000 })
}
