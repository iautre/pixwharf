export interface STSToken {
  provider: 'oss' | 'cos' | 'local'
  accessKeyId: string
  accessKeySecret: string
  stsToken: string
  tmpSecretId?: string
  tmpSecretKey?: string
  sessionToken?: string
  startTime?: number
  expiredTime?: number
  bucket: string
  region: string
  endpoint?: string
  dir?: string
}

export interface DriverInfo {
  id: number
  provider: string
  bucket: string
  region: string
  endpoint: string
  stsEndpoint: string
  key: string
  secret: string
  dir: string
  style: string
  domain: string
  cdn: string
  status: number
  created?: string
  assumeRole?: {
    durationSeconds?: number
    roleArn?: string
    roleSessionName?: string
  }
}

export interface DriverParams {
  provider: string
  bucket: string
  region: string
  endpoint: string
  stsEndpoint: string
  key: string
  secret: string
  dir: string
  style: string
  domain: string
  cdn: string
  durationSeconds?: number
  roleArn?: string
  roleSessionName?: string
}

export const PROVIDERS = [
  { value: 'oss', label: '阿里云 OSS' },
  { value: 'cos', label: '腾讯云 COS' },
  { value: 'local', label: '本地存储' },
]

export interface MigrateParams {
  sourceDriverId: number
  targetDriverId: number
  deleteSource?: boolean
}

export interface MigrationFailure {
  fileId: number
  key: string
  path: string
  error: string
}

export interface MigrationResult {
  total: number
  migrated: number
  skipped: number
  failed: number
  failures?: MigrationFailure[]
}
