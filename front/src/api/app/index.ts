import axios from 'axios'
import type { AppInfo, AddAppParams, UpdateAppParams } from '@/types/app'

export function getAppList() {
  return axios.get<AppInfo[]>('/api/app')
}

export function addApp(data: AddAppParams) {
  return axios.post<AppInfo>('/api/app', data)
}

export function updateApp(id: number, data: UpdateAppParams) {
  return axios.put<AppInfo>(`/api/app/${id}`, data)
}

export function deleteApp(id: number) {
  return axios.delete(`/api/app/${id}`)
}
