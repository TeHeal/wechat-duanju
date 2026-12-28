// 单元测试环境：提供一个最小的 wx 全局对象，各测试按需替换具体方法。
import { beforeEach, vi } from 'vitest'

function makeWx() {
  return {
    request: vi.fn(),
    uploadFile: vi.fn(),
    login: vi.fn((o: { success?: (r: { code: string }) => void }) => o.success?.({ code: 'code-1' })),
    getStorageSync: vi.fn(() => ''),
    setStorageSync: vi.fn(),
    removeStorageSync: vi.fn(),
    showToast: vi.fn(),
    showModal: vi.fn(),
    getAccountInfoSync: vi.fn(() => ({ miniProgram: { envVersion: 'develop', appId: 'wx0', version: '' } })),
  }
}

beforeEach(() => {
  ;(globalThis as unknown as { wx: ReturnType<typeof makeWx> }).wx = makeWx()
})
