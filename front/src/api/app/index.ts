import axios from 'axios'
import type { AppInfo, AddAppParams, UpdateAppParams } from '@/types/app'

export function getAppList() {
  return axios.get<AppInfo[]>('/api/apps')
}

export function addApp(data: AddAppParams) {
  return axios.post<AppInfo>('/api/apps', data)
}

export function updateApp(id: number, data: UpdateAppParams) {
  return axios.patch<AppInfo>(`/api/apps/${id}`, data)
}

export function deleteApp(id: number) {
  return axios.delete(`/api/apps/${id}`)
}
