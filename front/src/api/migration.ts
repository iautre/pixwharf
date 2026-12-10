import axios from 'axios'
import type { MigrationTask, MigrateParams } from '@/types/migration'

export function startMigration(data: MigrateParams) {
  return axios.post<MigrationTask>('/api/migrations', data)
}

export function getMigrationTask(id: number) {
  return axios.get<MigrationTask>(`/api/migrations/${id}`)
}

export function listMigrations(limit = 20) {
  return axios.get<MigrationTask[]>('/api/migrations', { params: { limit } })
}

export function cancelMigration(id: number) {
  return axios.patch(`/api/migrations/${id}`, { status: 'cancelled' })
}
