// 极简全局状态：get / set / subscribe，加上把状态同步到页面或组件 data 的 bindStore。
// 全局只放跨页面共享的数据（登录态、用户、余额、会员），其他数据留在页面自己的 data 里。

export type Listener<S> = (state: S, prev: S) => void

export interface Store<S extends object> {
  get(): S
  set(patch: Partial<S> | ((s: S) => Partial<S>)): void
  subscribe(fn: Listener<S>): () => void
  /** 恢复初始值（退出登录时用） */
  reset(): void
}

export function createStore<S extends object>(initial: S): Store<S> {
  let state = { ...initial }
  const listeners = new Set<Listener<S>>()

  const emit = (prev: S) => {
    Array.from(listeners).forEach((fn) => fn(state, prev))
  }

  return {
    get: () => state,
    set(patch) {
      const p = typeof patch === 'function' ? patch(state) : patch
      const changed = Object.keys(p).some((k) => !Object.is(p[k as keyof S], state[k as keyof S]))
      if (!changed) return
      const prev = state
      state = { ...state, ...p }
      emit(prev)
    },
    subscribe(fn) {
      listeners.add(fn)
      return () => listeners.delete(fn)
    },
    reset() {
      const prev = state
      state = { ...initial }
      emit(prev)
    },
  }
}

/** 能接收 setData 的对象：页面或组件实例。 */
export interface DataTarget {
  setData(data: Record<string, unknown>): void
}

/**
 * 把 store 里选出的字段同步到页面/组件的 data：立即同步一次，之后只在选出的字段变化时 setData 变化的部分。
 * 返回解绑函数，在页面 onUnload 或组件 detached 时调用。
 */
export function bindStore<S extends object, D extends Record<string, unknown>>(
  target: DataTarget,
  store: Store<S>,
  select: (s: S) => D,
): () => void {
  let last = select(store.get())
  target.setData({ ...last })
  return store.subscribe((s) => {
    const next = select(s)
    const diff: Record<string, unknown> = {}
    let changed = false
    for (const k of Object.keys(next)) {
      if (!Object.is(next[k], last[k])) {
        diff[k] = next[k]
        changed = true
      }
    }
    last = next
    if (changed) target.setData(diff)
  })
}
