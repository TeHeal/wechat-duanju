import { describe, expect, it } from 'vitest'
import { ApiError, humanize, isApiError } from '../src/services/errors'

describe('humanize', () => {
  it('网络错误可重试', () => {
    expect(humanize(ApiError.network('request:fail timeout'))).toMatchObject({ kind: 'network', retryable: true })
  })
  it('取消不提示', () => {
    expect(humanize(ApiError.aborted())).toMatchObject({ kind: 'aborted', text: '' })
  })
  it('5xx 不显示技术信息', () => {
    const h = humanize(new ApiError('http', 500, 500, 'dgraph: connection refused'))
    expect(h.kind).toBe('fault')
    expect(h.text).not.toContain('dgraph')
  })
  it('4xx 显示后端给的中文原因', () => {
    expect(humanize(new ApiError('http', 409, 409, '这一集已经解锁过了')).text).toBe('这一集已经解锁过了')
  })
  it('4xx 的英文错误码换成通用文案', () => {
    expect(humanize(new ApiError('http', 400, 400, 'ERR_BAD_REQUEST')).text).not.toContain('ERR_')
  })
  it('非接口错误按故障处理', () => {
    expect(humanize(new TypeError('x is undefined')).kind).toBe('fault')
  })
  it('isApiError 不依赖 instanceof', () => {
    expect(isApiError({ isApiError: true })).toBe(true)
    expect(isApiError(new Error('x'))).toBe(false)
  })
})
