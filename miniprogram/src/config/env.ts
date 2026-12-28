// 运行环境与后端地址：按小程序版本（开发版 / 体验版 / 正式版）切换。
// 开源使用者：把下面的 trial / release 地址换成自己的域名（需在公众平台配置为合法域名）。

import { DEV_API_OVERRIDE } from './dev-override'

export type EnvName = 'develop' | 'trial' | 'release'

const API_BASE: Record<EnvName, string> = {
  develop: 'http://127.0.0.1:8088/api/v1',
  trial: 'https://api.example.com/api/v1',
  release: 'https://api.example.com/api/v1',
}

let cached: EnvName | null = null

/** 当前小程序版本；取不到时按开发版处理。 */
export function currentEnv(): EnvName {
  if (cached) return cached
  let env: EnvName = 'develop'
  try {
    const v = wx.getAccountInfoSync().miniProgram.envVersion
    if (v === 'trial' || v === 'release') env = v
  } catch {
    // 单元测试或极老版本基础库：按开发版处理
  }
  cached = env
  return env
}

/** 后端接口前缀，例如 https://api.example.com/api/v1 */
export function apiBase(): string {
  const env = currentEnv()
  if (env === 'develop' && DEV_API_OVERRIDE) return DEV_API_OVERRIDE
  return API_BASE[env]
}

/** 是否开发版：开发版才显示调试入口（组件演示页等）。 */
export function isDevelop(): boolean {
  return currentEnv() === 'develop'
}

/** 仅测试用：清除缓存的环境。 */
export function resetEnvForTest(): void {
  cached = null
}
