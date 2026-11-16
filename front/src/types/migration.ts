export type MigrationMode = 'copy' | 'switch'

export type MigrationStatus =
  | 'pending'
  | 'running'
  | 'success'
  | 'failed'
  | 'canceled'
  | 'interrupted'

export interface MigrationFailure {
  fileId: number
  key: string
  path: string
  error: string
}

export interface MigrationTask {
  id: number
  sourceDriverId: number
  targetDriverId: number
  mode: MigrationMode
  deleteSource: boolean
  keepPath: boolean
  force: boolean
  status: MigrationStatus
  total: number
  done: number
  skipped: number
  failed: number
  percent: number
  message: string
  failures?: MigrationFailure[]
  created?: string
  updated?: string
  finished?: string
}

export interface MigrateParams {
  sourceDriverId: number
  targetDriverId: number
  mode: MigrationMode
  deleteSource?: boolean
  keepPath?: boolean
  force?: boolean
}

export const MIGRATION_MODES: { value: MigrationMode; label: string; desc: string }[] = [
  {
    value: 'copy',
    label: '迁移数据',
    desc: '逐个读取源对象写入目标存储，完成后改写指向并重建 webp 衍生图',
  },
  {
    value: 'switch',
    label: '只切换指向',
    desc: '不复制任何数据，仅把已有文件指向新驱动，适用于已自行同步过数据',
  },
]
