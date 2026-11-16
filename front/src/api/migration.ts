import axios from 'axios'
import type { MigrationTask, MigrateParams } from '@/types/migration'

export function startMigration(data: MigrateParams) {
  return axios.post<MigrationTask>('/api/migration', data)
}

export function getMigrationTask(id: number) {
  return axios.get<MigrationTask>(`/api/migration/${id}`)
}

export function listMigrations(limit = 20) {
  return axios.get<MigrationTask[]>('/api/migration', { params: { limit } })
}

export function cancelMigration(id: number) {
  return axios.post(`/api/migration/${id}/cancel`)
}
