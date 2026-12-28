import { describe, expect, it } from 'vitest'
import { buildExtParam, isPlayerError, parseExtParam, playletUrl, toSerialNo } from '../src/player/player'

const ticket = { dramaId: '100001', srcAppid: 'wx0000000000000000', lockData: 'x', freeEpisodes: 10, totalEpisodes: 80, price: 40, expireAt: 0 }

describe('player', () => {
  it('playletUrl 拼出插件播放页地址', () => {
    expect(playletUrl({ ...ticket, serialNo: 3 }, 'd01')).toBe(
      'plugin-private://wx94a6522b1d640c3b/pages/playlet/playlet?dramaId=100001&srcAppid=wx0000000000000000&serialNo=3&extParam=id%3Dd01',
    )
    expect(playletUrl(ticket, 'd01')).not.toContain('serialNo')
  })
  it('extParam 往返，兼容已解码和多参数', () => {
    expect(parseExtParam(encodeURIComponent(buildExtParam('d01')))).toBe('d01')
    expect(parseExtParam('id=m100001')).toBe('m100001')
    expect(parseExtParam('from=share&id=d02')).toBe('d02')
    expect(parseExtParam('')).toBe('')
    expect(parseExtParam('%E0%A4%A')).toBe('')
  })
})

describe('isPlayerError', () => {
  it('识别播放器报错类事件', () => {
    expect(isPlayerError('REQUEST_ERROR')).toBe(true)
    expect(isPlayerError('VIDEO_ERROR')).toBe(true)
    expect(isPlayerError('VIDEO_REMOVED')).toBe(true)
    expect(isPlayerError('START_PLAY')).toBe(false)
    expect(isPlayerError('CHANGE_SERIAL')).toBe(false)
  })
})

describe('toSerialNo', () => {
  it('数字和数字字符串都能转成集号', () => {
    expect(toSerialNo(3)).toBe(3)
    expect(toSerialNo('1')).toBe(1)
    expect(toSerialNo('0')).toBe(0)
    expect(toSerialNo('')).toBe(0)
    expect(toSerialNo(undefined)).toBe(0)
    expect(toSerialNo('1.5')).toBe(0)
  })
})
