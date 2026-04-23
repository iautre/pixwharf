export interface STSToken {
  accessKeyId: string
  accessKeySecret: string
  stsToken: string
  bucket: string
  region: string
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
  { value: 's3', label: 'AWS S3' },
  { value: 'minio', label: 'MinIO' },
]
