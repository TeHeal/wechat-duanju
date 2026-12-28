// 追剧与观看历史接口。规格见 docs/specs/0006-follow-and-history.md。
import type { components } from '../../typings/api.gen'
import { request } from './request'
import type { RequestScope } from './request'
import { markStale } from '../utils/freshness'

/** 「追剧」页的数据键：追剧、看剧、清空历史后标记过期，回到追剧页时刷新 */
export const FOLLOW_DATA = 'follow'

export type DramaRelation = components['schemas']['DramaRelation']
export type WatchItem = components['schemas']['WatchItem']
export type WatchPage = components['schemas']['WatchPage']

const enc = encodeURIComponent

export function getRelation(id: string, scope?: RequestScope): Promise<DramaRelation> {
  return request<DramaRelation>(`/dramas/${enc(id)}/me`, { scope })
}

/** 加入或取消追剧（幂等），返回最新关系。 */
export async function setFollow(id: string, on: boolean): Promise<DramaRelation> {
  const r = await request<DramaRelation>(`/dramas/${enc(id)}/follow`, { method: on ? 'PUT' : 'DELETE' })
  markStale(FOLLOW_DATA)
  return r
}

export function listFollows(cursor: string | null, scope?: RequestScope): Promise<WatchPage> {
  return request<WatchPage>('/me/follows', { query: { cursor: cursor || undefined }, scope })
}

export function listHistory(cursor: string | null, scope?: RequestScope): Promise<WatchPage> {
  return request<WatchPage>('/me/history', { query: { cursor: cursor || undefined }, scope })
}

/** 上报看到第几集（播放器切集时调用）。 */
export async function reportWatch(dramaId: string, serialNo: number): Promise<unknown> {
  const r = await request('/me/history', { method: 'POST', body: { dramaId, serialNo } })
  markStale(FOLLOW_DATA)
  return r
}

export async function clearHistory(): Promise<unknown> {
  const r = await request('/me/history', { method: 'DELETE' })
  markStale(FOLLOW_DATA)
  return r
}
