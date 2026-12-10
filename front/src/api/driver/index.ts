import axios from 'axios'
import type { DriverInfo, DriverParams, STSToken } from '@/types/driver'

export function getDriverList() {
  return axios.get<DriverInfo[]>('/api/drivers')
}

export function addDriver(data: DriverParams) {
  return axios.post<DriverInfo>('/api/drivers', data)
}

export function updateDriver(id: number, data: DriverParams) {
  return axios.patch<DriverInfo>(`/api/drivers/${id}`, data)
}

export function deleteDriver(id: number) {
  return axios.delete(`/api/drivers/${id}`)
}

export function getStsToken() {
  return axios.get<STSToken>('/api/sts-tokens')
}
