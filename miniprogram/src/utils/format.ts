// 展示用的格式化。金额一律以整数"分"传入，泡泡为整数个。

/** 分 → 元的显示：600 → "6"，990 → "9.9"，1234 → "12.34" */
export function formatYuan(fen: number): string {
  const yuan = Math.trunc(fen) / 100
  return yuan.toFixed(2).replace(/\.?0+$/, '')
}

/** 泡泡数量：千分位，1280 → "1,280" */
export function formatCoins(n: number): string {
  return Math.trunc(n).toString().replace(/\B(?=(\d{3})+(?!\d))/g, ',')
}

/** 播放量、点赞数：9999 → "9999"，12345 → "1.2万"，123456789 → "1.2亿" */
export function formatCount(n: number): string {
  if (n < 10000) return String(Math.max(0, Math.trunc(n)))
  if (n < 100000000) return `${trimOne(n / 10000)}万`
  return `${trimOne(n / 100000000)}亿`
}

function trimOne(v: number): string {
  // 向下取一位小数，避免 99999 显示成 "10.0万"
  return (Math.floor(v * 10) / 10).toFixed(1).replace(/\.0$/, '')
}

/** 集数说明：完结 "全80集"，连载 "更新至12集" */
export function formatEpisodes(total: number, finished: boolean): string {
  return finished ? `全${total}集` : `更新至${total}集`
}

/** 时长秒数 → "01:23" 或 "1:02:03" */
export function formatDuration(sec: number): string {
  const s = Math.max(0, Math.floor(sec))
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  const pad = (x: number) => String(x).padStart(2, '0')
  return h > 0 ? `${h}:${pad(m)}:${pad(s % 60)}` : `${pad(m)}:${pad(s % 60)}`
}

/** 秒级时间戳 → 今年内 "12-26 14:03"，往年 "2025-12-26 14:03" */
export function formatDateTime(sec: number, now = new Date()): string {
  const d = new Date(sec * 1000)
  const pad = (x: number) => String(x).padStart(2, '0')
  const md = `${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
  return d.getFullYear() === now.getFullYear() ? md : `${d.getFullYear()}-${md}`
}

/** 泡泡变动：+600 / -40 */
export function formatCoinDelta(n: number): string {
  return n > 0 ? `+${formatCoins(n)}` : `-${formatCoins(-n)}`
}

/** 秒级时间戳 → "2027-01-25" */
export function formatDate(sec: number): string {
  const d = new Date(sec * 1000)
  const pad = (x: number) => String(x).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

/** 每天多少钱：3990 分 / 30 天 → "1.33"（向上取到分，不夸大优惠） */
export function formatPerDay(fen: number, days: number): string {
  return formatYuan(Math.ceil(fen / Math.max(1, days)))
}
