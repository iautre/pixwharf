export interface ExifMeta {
  // 相机
  make?: string
  model?: string
  lensModel?: string
  software?: string
  // 拍摄参数
  fNumber?: string
  exposureTime?: string
  iso?: number
  focalLength?: string
  // 时间与尺寸
  dateTaken?: string
  width?: number
  height?: number
  // GPS
  latitude?: number
  longitude?: number
  altitude?: number
}

export interface FileInfo {
  key: string
  url: string
  thumbUrl?: string
  name: string
  size: number
  md5: string
  mime?: string
  width?: number
  height?: number
  created?: string
  remark?: string
  tags?: string[]
  meta?: ExifMeta
}

export interface FileListResult {
  list: FileInfo[]
  total: number
}

export interface FileParam {
  path: string
  name: string
  size: number
  mime: string
  bizName?: string
  bizKey?: string
  // EXIF
  make?: string
  model?: string
  lensModel?: string
  software?: string
  fNumber?: string
  exposureTime?: string
  iso?: number
  focalLength?: string
  dateTaken?: string
  latitude?: number
  longitude?: number
  altitude?: number
  imgWidth?: number
  imgHeight?: number
}
