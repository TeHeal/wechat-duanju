// 健康检查：用于"关于"里显示服务版本，也用来确认请求封装和后端地址可用。
import type { components } from '../../typings/api.gen'
import { request } from './request'
import type { RequestScope } from './request'

export type Health = components['schemas']['Health']

export function getHealth(scope?: RequestScope): Promise<Health> {
  return request<Health>('/healthz', { auth: false, scope })
}
