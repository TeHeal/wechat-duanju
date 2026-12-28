// 剧目展示：把接口返回的剧卡片转换成页面直接用的字段（角标文字、集数、热度）。
import type { components } from '../../typings/api.gen'
import { formatCount, formatEpisodes } from './format'

type DramaCard = components['schemas']['DramaCard']

export interface CardView extends DramaCard {
  badgeText: string
  episodesText: string
  heatText: string
}

const BADGE_TEXT: Record<DramaCard['badge'], string> = { none: '', new: '新剧', hot: '热播', finished: '完结' }

export function toCardView(d: DramaCard): CardView {
  return {
    ...d,
    badgeText: BADGE_TEXT[d.badge] ?? '',
    episodesText: formatEpisodes(d.totalEpisodes, d.status === 'finished'),
    heatText: formatCount(d.heat),
  }
}

const CATEGORY_NAME: Record<string, string> = {
  sweet: '甜宠', comeback: '逆袭', costume: '古装', urban: '都市', suspense: '悬疑', family: '萌宝家庭', fantasy: '玄幻',
}

/** 分类名（与后端 drama.Categories 一致，接口只返回 key 时使用）。 */
export function categoryName(key: string): string {
  return CATEGORY_NAME[key] ?? ''
}

export interface TitlePart {
  text: string
  hit: boolean
}

/** 把标题按关键词切开，用于搜索结果高亮。不区分大小写，只高亮第一个命中。 */
export function highlight(title: string, keyword: string): TitlePart[] {
  const k = keyword.trim()
  const at = k ? title.toLowerCase().indexOf(k.toLowerCase()) : -1
  if (at < 0) return [{ text: title, hit: false }]
  return [
    { text: title.slice(0, at), hit: false },
    { text: title.slice(at, at + k.length), hit: true },
    { text: title.slice(at + k.length), hit: false },
  ].filter((p) => p.text !== '')
}

export interface EpisodeRange {
  label: string
  start: number
  end: number
}

/** 选集分组：每组 size 集，"1-30"、"31-60"…… */
export function episodeRanges(total: number, size = 30): EpisodeRange[] {
  const out: EpisodeRange[] = []
  for (let start = 1; start <= total; start += size) {
    const end = Math.min(start + size - 1, total)
    out.push({ label: `${start}-${end}`, start, end })
  }
  return out
}

type WatchItem = components['schemas']['WatchItem']

export interface WatchView extends CardView {
  lastSerialNo: number
  hasUpdate: boolean
  /** "看到第 3 集" / "还没开始看" */
  progressText: string
  /** 进度百分比（0–100），用于进度条 */
  percent: number
}

export function toWatchView(w: WatchItem): WatchView {
  const c = toCardView(w.drama)
  const total = Math.max(1, w.drama.totalEpisodes)
  return {
    ...c,
    lastSerialNo: w.lastSerialNo,
    hasUpdate: w.hasUpdate,
    progressText: w.lastSerialNo > 0 ? `看到第 ${w.lastSerialNo} 集` : '还没开始看',
    percent: Math.round((Math.min(w.lastSerialNo, total) / total) * 100),
  }
}
