import axios from 'axios'
import type { ProfileInfo } from '@/types/account'
import type { SystemSettings } from './types'

const API = '/api/v1'

export function getProfile() {
  return axios.get<ProfileInfo>(`${API}/users/me`)
}

/** 系统设置：注册开关等，仅管理员 */
export function getSystemSettings() {
  return axios.get<SystemSettings>(`${API}/settings`)
}

export function updateSystemSettings(data: SystemSettings) {
  return axios.patch<SystemSettings>(`${API}/settings`, data)
}

/** 用户列表，q 同时匹配昵称、邮箱、手机号 */
export function listUsers(params: { q?: string; limit?: number; offset?: number }) {
  return axios.get<{ items: any[]; total: number }>(`${API}/users`, { params })
}

/** 改启用状态或分组；不能改自己 */
export function updateUser(id: number, data: { enabled?: boolean; group?: string }) {
  return axios.patch(`${API}/users/${id}`, data)
}
