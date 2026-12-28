import { describe, expect, it, vi } from 'vitest'
import { bindStore, createStore } from '../src/stores/store'

describe('store', () => {
  it('只在值变化时通知', () => {
    const s = createStore({ a: 1, b: 'x' })
    const fn = vi.fn()
    s.subscribe(fn)
    s.set({ a: 1 })
    expect(fn).not.toHaveBeenCalled()
    s.set((st) => ({ a: st.a + 1 }))
    expect(fn).toHaveBeenCalledTimes(1)
    expect(s.get()).toEqual({ a: 2, b: 'x' })
  })

  it('bindStore 立即同步，之后只 setData 变化的字段，解绑后不再同步', () => {
    const s = createStore({ coins: 0, name: 'a', other: 1 })
    const setData = vi.fn()
    const unbind = bindStore({ setData }, s, (st) => ({ coins: st.coins, name: st.name }))
    expect(setData).toHaveBeenLastCalledWith({ coins: 0, name: 'a' })
    s.set({ other: 2 })
    expect(setData).toHaveBeenCalledTimes(1)
    s.set({ coins: 10 })
    expect(setData).toHaveBeenLastCalledWith({ coins: 10 })
    unbind()
    s.set({ coins: 20 })
    expect(setData).toHaveBeenCalledTimes(2)
  })

  it('reset 恢复初始值', () => {
    const s = createStore({ token: '' })
    s.set({ token: 't' })
    s.reset()
    expect(s.get().token).toBe('')
  })
})
