// 剧目接口：剧场、列表、搜索、详情、推荐流。规格见 docs/specs/0003-dramas-and-feed.md。
import type { components } from '../../typings/api.gen'
import { request } from './request'
import type { RequestScope } from './request'
import type { PageResult } from './paged-list'

export type DramaCard = components['schemas']['DramaCard']
export type DramaDetail = components['schemas']['DramaDetail']
export type Theater = components['schemas']['Theater']
export type Category = components['schemas']['Category']
export type FeedClip = components['schemas']['FeedClip']
export type DramaTab = 'featured' | 'ranking' | 'new' | 'finished'

export function getTheater(scope?: RequestScope): Promise<Theater> {
  return request<Theater>('/theater', { scope })
}

export interface ListQuery {
  tab: DramaTab
  category?: string
  cursor?: string | null
  limit?: number
}

export function listDramas(q: ListQuery, scope?: RequestScope): Promise<PageResult<DramaCard>> {
  return request<PageResult<DramaCard>>('/dramas', {
    query: { tab: q.tab, category: q.category || undefined, cursor: q.cursor || undefined, limit: q.limit },
    scope,
  })
}

export function searchDramas(keyword: string, cursor: string | null, scope?: RequestScope): Promise<PageResult<DramaCard>> {
  return request<PageResult<DramaCard>>('/dramas/search', { query: { q: keyword, cursor: cursor || undefined }, scope })
}

export function getDrama(id: string, scope?: RequestScope): Promise<DramaDetail> {
  return request<DramaDetail>(`/dramas/${encodeURIComponent(id)}`, { scope })
}

export function getFeed(cursor: string | null, scope?: RequestScope): Promise<PageResult<FeedClip>> {
  return request<PageResult<FeedClip>>('/feed', { query: { cursor: cursor || undefined, limit: 10 }, scope })
}
