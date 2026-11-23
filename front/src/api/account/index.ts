import axios from 'axios'
import type { ProfileInfo } from '@/types/account'
import type { SystemSettings } from './types'

export function getProfile() {
  return axios.get<ProfileInfo>('/api/auth/user/info')
}

/** 系统设置：注册开关等，仅管理员 */
export function getSystemSettings() {
  return axios.get<SystemSettings>('/api/auth/admin/config')
}

export function updateSystemSettings(data: SystemSettings) {
  return axios.put<SystemSettings>('/api/auth/admin/config', data)
}

/** 用户列表，q 同时匹配昵称、邮箱、手机号 */
export function listUsers(params: { q?: string; limit?: number; offset?: number }) {
  return axios.get<{ items: any[]; total: number }>('/api/auth/admin/users', { params })
}

/** 改启用状态或分组；不能改自己 */
export function updateUser(id: number, data: { enabled?: boolean; group?: string }) {
  return axios.patch(`/api/auth/admin/users/${id}`, data)
}
