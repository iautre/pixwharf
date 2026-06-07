import axios from 'axios'
import type { DriverInfo, DriverParams, MigrateParams, MigrationResult, STSToken } from '@/types/driver'

export function getDriverList() {
  return axios.get<DriverInfo[]>('/api/driver')
}

export function addDriver(data: DriverParams) {
  return axios.post<DriverInfo>('/api/driver', data)
}

export function updateDriver(id: number, data: DriverParams) {
  return axios.put<DriverInfo>(`/api/driver/${id}`, data)
}

export function deleteDriver(id: number) {
  return axios.delete(`/api/driver/${id}`)
}

export function getStsToken() {
  return axios.get<STSToken>('/api/file/sts')
}

export function migrateDriver(data: MigrateParams) {
  return axios.post<MigrationResult>('/api/file/migrate', data)
}
