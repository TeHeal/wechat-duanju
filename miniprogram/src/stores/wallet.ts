// 泡泡余额：「我的」、充值页、解锁面板共用。余额以后端为准，这里只缓存最近一次结果。
import { createStore } from './store'
import { registerSessionCleanup } from './session'
import { getWallet } from '../services/wallet'
import type { Wallet } from '../services/wallet'
import type { RequestScope } from '../services/request'

export interface WalletState {
  balance: number
  presentBalance: number
  /** 是否拿到过一次后端结果 */
  loaded: boolean
}

export const wallet = createStore<WalletState>({ balance: 0, presentBalance: 0, loaded: false })

registerSessionCleanup(() => wallet.reset())

export function setWallet(w: Wallet): void {
  wallet.set({ balance: w.balance, presentBalance: w.presentBalance, loaded: true })
}

/** 用解锁接口带回的扣后总余额更新（省一次查询）。赠送余额不知道变了多少，留到下次刷新。 */
export function setBalance(balance: number): void {
  wallet.set({ balance, loaded: true })
}

/** 从后端刷新余额。失败时抛出，由调用方决定是否提示。 */
export async function refreshWallet(scope?: RequestScope): Promise<WalletState> {
  setWallet(await getWallet(scope))
  return wallet.get()
}
