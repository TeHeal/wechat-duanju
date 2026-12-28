// 小程序入口：注入请求层需要的能力，处理全局错误。
// 充值钩子（onPaymentRequired）在里程碑 M5 接入。
import { configureRequest } from './services/request'
import { logError } from './services/errors'
import { ensureToken, relogin, restoreSession } from './stores/session'
import { setupPlayer } from './player/player'

App({
  onLaunch() {
    restoreSession()
    configureRequest({ getToken: ensureToken, relogin })
    setupPlayer()
    // 启动即静默登录，首个需要登录的请求不用再等
    ensureToken().catch((err: unknown) => logError('App.login', err))
  },
  onError(msg: string) {
    console.error('[App.onError]', msg)
  },
  onUnhandledRejection(res: { reason: unknown }) {
    logError('App.onUnhandledRejection', res.reason)
  },
})
