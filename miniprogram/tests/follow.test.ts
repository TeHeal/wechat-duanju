import { beforeEach, describe, expect, it } from 'vitest'
import { configureRequest, resetRequestForTest } from '../src/services/request'
import { resetEnvForTest } from '../src/config/env'
import { clearHistory, reportWatch, setFollow } from '../src/services/follow'
import { toWatchView } from '../src/utils/drama'
import { mockRequest, ok } from './wx-mock'

const card = { id: 'd01', title: '剧', coverUrl: '', tags: [], status: 'ongoing' as const, totalEpisodes: 80, heat: 12345, badge: 'none' as const }

beforeEach(() => {
  resetRequestForTest()
  resetEnvForTest()
  configureRequest({ getToken: async () => 't' })
})

describe('follow', () => {
  it('追剧用 PUT / DELETE，上报和清空走 /me/history', async () => {
    const calls = mockRequest([ok({ following: true, lastSerialNo: 0 }), ok({ following: false, lastSerialNo: 0 }), ok(null), ok(null)])
    await expect(setFollow('d01', true)).resolves.toMatchObject({ following: true })
    await setFollow('d01', false)
    await reportWatch('d01', 7)
    await clearHistory()
    expect(calls.map((c) => `${c.method} ${c.url.replace(/^.*\/api\/v1/, '')}`)).toEqual([
      'PUT /dramas/d01/follow',
      'DELETE /dramas/d01/follow',
      'POST /me/history',
      'DELETE /me/history',
    ])
    expect(calls[2]!.data).toEqual({ dramaId: 'd01', serialNo: 7 })
  })

  it('观看进度文字与百分比', () => {
    expect(toWatchView({ drama: card, lastSerialNo: 20, hasUpdate: true, at: 0 })).toMatchObject({ progressText: '看到第 20 集', percent: 25, hasUpdate: true, episodesText: '更新至80集' })
    expect(toWatchView({ drama: card, lastSerialNo: 0, hasUpdate: false, at: 0 })).toMatchObject({ progressText: '还没开始看', percent: 0 })
    expect(toWatchView({ drama: { ...card, totalEpisodes: 0 }, lastSerialNo: 3, hasUpdate: false, at: 0 }).percent).toBe(100)
  })
})
