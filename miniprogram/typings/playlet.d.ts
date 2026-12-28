// 官方短剧播放器插件（playlet-plugin）的类型：只声明本项目用到的部分，来源见 docs/wechat/player-plugin.md。
// 插件没有官方类型，这里自己维护；插件升级时对照官方接口文档更新。

export interface PlayletSerialItem {
  start_serial_no: number
  end_serial_no: number
  /** 1 已解锁，2 未解锁 */
  status: 1 | 2
}

export interface PlayletFreeItem {
  start_serial_no: number
  end_serial_no: number
}

export interface PlayletInfo {
  playerId: string
  srcAppid: string
  dramaId: string
  serialNo: number
  extParam: string
}

export interface PlayletCheckParam {
  serialNo: number
  /** 解密失败（如 session_key 过期）时插件会重试一次 */
  isRetry: boolean
  needToCancelAdTimer: boolean
}

/** onDataReport 的参数：event 为事件名，其余是公共字段（见 docs/wechat/player-plugin.md） */
export interface PlayletDataReport {
  event: string
  playerId?: string
  /** 实测是字符串（"1"），用 toSerialNo 转换 */
  serialNo?: number | string
  playTime?: number
  duration?: number
  totalCount?: number
  [k: string]: unknown
}

export interface PlayletPageManager {
  getInfo(): PlayletInfo
  setCanPlaySerialList(o: { serialList?: PlayletSerialItem[]; data?: string; freeList?: PlayletFreeItem[] }): void
  onCheckIsCanPlay(fn: (p: PlayletCheckParam) => void): void
  isCanPlay(o: { serialNo: number; serialList?: PlayletSerialItem[]; data?: string; useLastStatus?: boolean }): void
  showChargeDialog(): void
  hideChargeDialog(): void
  updateChargeDialogHeight(o: { height: number }): void
  emitCustomEvent(name: string, args?: unknown): void
  onCustomEvent(name: string, fn: (args: unknown) => void): void
  onShowChargeDialog(fn: () => void): void
  onDataReport(fn: (e: PlayletDataReport) => void): void
  /** 插件页里不能用 wx.navigateTo，改用这个（需用户至少点击过页面） */
  navigateTo(o: { url: string; success?: () => void; fail?: (e: unknown) => void }): void
  play(): void
  pause(): void
}

export interface PlayletPlugin {
  onPageLoad(fn: (info: { playerId: string }) => void): void
  PlayletManager: { getPageManager(playerId: string): PlayletPageManager }
  setLoggerConfig?(c: { info?: boolean; debug?: boolean; log?: boolean; warn?: boolean; error?: boolean }): void
  getPluginVersion?(): string
}
