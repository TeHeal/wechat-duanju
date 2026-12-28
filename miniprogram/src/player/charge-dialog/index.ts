// 解锁面板：播放器插件在半屏弹窗里渲染的我们自己的组件（genericsImplementation.playlet.charge-dialog）。
// 插件传入 playerId、srcAppid、dramaId、serialNo、extParam。不在页面树里，不能给页面绑事件，只能通过插件的页面管理器通信。
// 余额够：泡泡解锁本集；不够：去充值页，充值成功自动返回，再点解锁。也可以开通会员（全场免费看），开通后自动继续播放。
// 余额、会员与能否解锁都以后端为准。
import { openMemberFromPlayer, openRechargeFromPlayer, pageManager, playerState, recheck, unlockWithCoins } from '../player'
import { toast } from '../../utils/feedback'
import { formatCoins } from '../../utils/format'
import { humanize, isApiError, logError } from '../../services/errors'
import { bindStore } from '../../stores/store'
import { refreshWallet, wallet } from '../../stores/wallet'
import { member } from '../../stores/member'

const unbinds = new WeakMap<object, () => void>() // 组件实例 → 解绑余额

Component({
  properties: {
    playerId: { type: String, value: '' },
    srcAppid: { type: String, value: '' },
    dramaId: { type: String, value: '' },
    serialNo: { type: Number, value: 0 },
    extParam: { type: String, value: '' },
  },
  data: { price: 0, balance: 0, balanceText: '0', loaded: false, enough: false, lack: 0, busy: false },
  observers: {
    'playerId, serialNo'(playerId: string) {
      const s = playerState(playerId)
      if (s) this.setPrice(s.access?.price ?? s.ticket?.price ?? 0)
    },
    'price, balance'(price: number, balance: number) {
      this.setData({ enough: balance >= price, lack: Math.max(0, price - balance), balanceText: formatCoins(balance) })
    },
  },
  lifetimes: {
    attached() {
      const offWallet = bindStore(this, wallet, (s) => ({ balance: s.balance, loaded: s.loaded }))
      // 刚开通会员（从会员页返回）：重新判断这一集，能看就关闭面板继续播
      const offMember = member.subscribe((s, prev) => {
        if (s.active && !prev.active) {
          recheck(this.data.playerId, this.data.serialNo).catch((err: unknown) => logError('charge.recheck', err))
        }
      })
      unbinds.set(this, () => {
        offWallet()
        offMember()
      })
      const pm = pageManager(this.data.playerId)
      pm?.onCustomEvent('charge:update', (a) => {
        const price = (a as { price?: number } | undefined)?.price
        if (typeof price === 'number') this.setPrice(price)
      })
      if (!wallet.get().loaded) refreshWallet().catch((err: unknown) => logError('charge.wallet', err))
    },
    detached() {
      unbinds.get(this)?.()
      unbinds.delete(this)
    },
  },
  methods: {
    setPrice(price: number) {
      this.setData({ price })
    },
    async onUnlock() {
      if (this.data.busy) return
      if (!this.data.enough) {
        this.onRecharge()
        return
      }
      this.setData({ busy: true })
      try {
        await unlockWithCoins(this.data.playerId, this.data.serialNo)
      } catch (err) {
        if (isApiError(err) && err.status === 402) {
          // 后端说余额不够（本地缓存的余额过期了）：刷新后面板会切到「去充值」
          await refreshWallet().catch(() => undefined)
          toast('泡泡不够啦，先充值一下吧')
        } else {
          logError('charge.unlock', err)
          toast(humanize(err).text)
        }
      } finally {
        this.setData({ busy: false })
      }
    },
    onRecharge() {
      openRechargeFromPlayer(this.data.playerId).catch((err: unknown) => {
        logError('charge.recharge', err)
        toast('打开充值页失败，请稍后再试')
      })
    },
    onMember() {
      openMemberFromPlayer(this.data.playerId).catch((err: unknown) => {
        logError('charge.member', err)
        toast('打开会员页失败，请稍后再试')
      })
    },
    onClose() {
      pageManager(this.data.playerId)?.hideChargeDialog()
    },
  },
})
