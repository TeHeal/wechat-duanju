// 轻提示与确认框：统一封装微信原生接口。
// 规则：确认框标题用问句，按钮写动作名（"解锁"而不是"确定"）；危险操作用 danger。

import { palette } from '../styles/palette'

export function toast(text: string, icon: 'none' | 'success' = 'none'): void {
  if (!text) return
  wx.showToast({ title: text, icon, duration: icon === 'success' ? 1500 : 2000 })
}

export interface ConfirmOptions {
  title: string
  content?: string
  confirmText: string
  cancelText?: string
  /** 收不回的操作：确认按钮用危险色 */
  danger?: boolean
}

/** 确认框，用户点确认返回 true。 */
export function confirm(o: ConfirmOptions): Promise<boolean> {
  return new Promise((resolve) => {
    wx.showModal({
      title: o.title,
      content: o.content ?? '',
      confirmText: o.confirmText,
      cancelText: o.cancelText ?? '取消',
      confirmColor: o.danger ? palette.danger : palette.primary,
      success: (res) => resolve(res.confirm),
      fail: () => resolve(false),
    })
  })
}
