// 播放接口：播放票据、单集判断。规格见 docs/specs/0004-playback-and-unlock.md。
import type { components } from '../../typings/api.gen'
import { request } from './request'

export type PlayTicket = components['schemas']['PlayTicket']
export type EpisodeAccess = components['schemas']['EpisodeAccess']

export function getPlayTicket(id: string, serialNo?: number): Promise<PlayTicket> {
  return request<PlayTicket>(`/dramas/${encodeURIComponent(id)}/play`, { query: { serialNo } })
}

export function getEpisodeAccess(id: string, no: number): Promise<EpisodeAccess> {
  return request<EpisodeAccess>(`/dramas/${encodeURIComponent(id)}/episodes/${no}/access`)
}
