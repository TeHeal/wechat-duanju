// 客户端异常上报：把播放器等第三方组件的报错发给后端写日志，线上出问题时不用让用户开调试也能排查。
// 上报失败不影响使用，静默忽略；每次启动最多报 MAX 条，防止刷屏。
import { request } from './request'

const MAX = 30
let sent = 0

/** 上报一条客户端异常。detail 会转成 JSON 字符串（截断到 2000 字），不要放隐私数据。 */
export function reportClientEvent(where: string, event: string, detail?: unknown): void {
  if (sent >= MAX) return
  sent++
  let text: string | undefined
  if (detail !== undefined) {
    try {
      text = JSON.stringify(detail).slice(0, 2000)
    } catch {
      text = String(detail).slice(0, 2000)
    }
  }
  request('/client/events', {
    method: 'POST',
    body: { where: where.slice(0, 64), event: event.slice(0, 64), detail: text },
  }).catch(() => {
    // 上报本身失败就算了
  })
}

/** 仅测试用：重置计数。 */
export function resetClientLogForTest(): void {
  sent = 0
}
