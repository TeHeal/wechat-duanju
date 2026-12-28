// 会员状态：「我的」、会员页、解锁面板共用。是否有效以后端为准。
import { createStore } from './store'
import { registerSessionCleanup } from './session'
import { getMembership } from '../services/member'
import type { Membership } from '../services/member'
import type { RequestScope } from '../services/request'

export interface MemberState {
  active: boolean
  /** 到期时间（秒），0 表示从未开通 */
  expireAt: number
  loaded: boolean
}

export const member = createStore<MemberState>({ active: false, expireAt: 0, loaded: false })

registerSessionCleanup(() => member.reset())

export function setMember(m: Membership): void {
  member.set({ active: m.active, expireAt: m.expireAt, loaded: true })
}

export async function refreshMember(scope?: RequestScope): Promise<MemberState> {
  setMember(await getMembership(scope))
  return member.get()
}
