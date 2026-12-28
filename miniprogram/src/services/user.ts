// 用户资料接口。
import type { components } from '../../typings/api.gen'
import { request, upload } from './request'
import type { RequestScope } from './request'

export type User = components['schemas']['User']
export type ProfilePatch = components['schemas']['UpdateProfileRequest']

export function getMe(scope?: RequestScope): Promise<User> {
  return request<User>('/me', { scope })
}

export function updateProfile(patch: ProfilePatch): Promise<User> {
  return request<User>('/me/profile', { method: 'PUT', body: patch })
}

/** 上传头像临时文件，返回可以用于 updateProfile 的地址。 */
export async function uploadAvatar(tempFilePath: string): Promise<string> {
  const r = await upload<components['schemas']['Avatar']>('/me/avatar', tempFilePath)
  return r.url
}
