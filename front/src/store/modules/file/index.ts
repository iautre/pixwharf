import { defineStore } from 'pinia'
import OSS from 'ali-oss'
import axios from 'axios'
import exifr from 'exifr'
import { saveFile, getFileList, deleteFile, uploadFile } from '@/api/file'
import type { FileInfo, FileParam } from '@/types/file'
import type { STSToken } from '@/types/driver'

interface FileState {
  files: FileInfo[]
  uploading: boolean
  uploadPercent: number
  ossClient: OSS | null
  cosClient: any | null
  stsToken: STSToken | null
  currentAppId: number | null
}

function fetchSts(appId: number | null) {
  const url = appId ? `/api/file/sts?appId=${appId}` : '/api/file/sts'
  return axios.get<STSToken>(url)
}

// 从图片文件提取 EXIF 元数据
async function extractExif(file: File): Promise<Partial<FileParam>> {
  try {
    if (!file.type.startsWith('image/') && !file.name.match(/\.(jpg|jpeg|tiff|heic|heif|arw|cr2|nef|dng)$/i)) {
      return {}
    }
    // 读取全部 EXIF，不设 pick 限制
    const exif = await exifr.parse(file, { tiff: true, exif: true, gps: true, ifd1: false }) as Record<string, any> | null
    if (!exif) return {}

    // 快门速度格式化：0.004 → "1/250"
    let exposureTime = ''
    const et = exif.ExposureTime
    if (et != null) {
      exposureTime = et >= 1 ? `${et}s` : `1/${Math.round(1 / et)}`
    }

    // 光圈：2.8 → "f/2.8"
    const fn = exif.FNumber
    const fNumber = fn != null ? `f/${typeof fn === 'number' ? fn.toFixed(fn % 1 === 0 ? 0 : 1) : fn}` : ''

    // 焦距：50 → "50mm"
    const fl = exif.FocalLength
    const focalLength = fl != null ? `${Math.round(fl)}mm` : ''

    // ISO：多种字段名
    const iso: number = exif.ISO ?? exif.ISOSpeedRatings ?? exif.PhotographicSensitivity ?? 0

    // 尺寸：PixelXDimension 比 ImageWidth 更准确
    const imgWidth: number = exif.PixelXDimension ?? exif.ExifImageWidth ?? exif.ImageWidth ?? 0
    const imgHeight: number = exif.PixelYDimension ?? exif.ExifImageHeight ?? exif.ImageHeight ?? 0

    // 拍摄时间
    const dt = exif.DateTimeOriginal ?? exif.DateTime ?? exif.CreateDate
    const dateTaken = dt ? (dt instanceof Date ? dt.toISOString() : new Date(dt).toISOString()) : ''

    return {
      make: exif.Make ?? '',
      model: exif.Model ?? '',
      lensModel: exif.LensModel ?? exif.Lens ?? '',
      software: exif.Software ?? '',
      fNumber,
      exposureTime,
      iso,
      focalLength,
      dateTaken,
      latitude: exif.latitude ?? exif.GPSLatitude ?? 0,
      longitude: exif.longitude ?? exif.GPSLongitude ?? 0,
      altitude: exif.GPSAltitude ?? 0,
      imgWidth,
      imgHeight,
    }
  } catch (e) {
    console.warn('[exifr] 解析失败', e)
    return {}
  }
}

export const useFileStore = defineStore('file', {
  state: (): FileState => ({
    files: [],
    uploading: false,
    uploadPercent: 0,
    ossClient: null,
    cosClient: null,
    stsToken: null,
    currentAppId: null,
  }),
  actions: {
    resetUploadClient() {
      this.ossClient = null
      this.cosClient = null
      this.stsToken = null
    },

    async initStorage(appId: number | null = null) {
      if (appId !== this.currentAppId) {
        this.resetUploadClient()
        this.currentAppId = appId
      }
      if (!this.stsToken) {
        const res = await fetchSts(appId)
        this.stsToken = (res as any).data ?? res
      }
      const t = this.stsToken!
      if (t.provider === 'oss') {
        this.ossClient = new OSS({
          region: t.region,
          endpoint: t.endpoint || undefined,
          accessKeyId: t.accessKeyId,
          accessKeySecret: t.accessKeySecret,
          stsToken: t.stsToken,
          bucket: t.bucket,
          refreshSTSToken: async () => {
            const r = await fetchSts(this.currentAppId)
            const info = (r as any).data ?? r
            this.stsToken = info
            return { accessKeyId: info.accessKeyId, accessKeySecret: info.accessKeySecret, stsToken: info.stsToken }
          },
          refreshSTSTokenInterval: 300_000,
        })
      } else if (t.provider === 'cos') {
        const COS = (await import('cos-js-sdk-v5')).default
        this.cosClient = new COS({
          getAuthorization: (_options: any, callback: any) => {
            const token = this.stsToken!
            callback({
              TmpSecretId: token.tmpSecretId || token.accessKeyId,
              TmpSecretKey: token.tmpSecretKey || token.accessKeySecret,
              SecurityToken: token.sessionToken || token.stsToken,
              StartTime: token.startTime,
              ExpiredTime: token.expiredTime,
            })
          },
        })
      }
    },

    async upload(file: File, appId: number | null = null): Promise<FileInfo> {
      if (!this.stsToken || appId !== this.currentAppId) await this.initStorage(appId)
      this.uploading = true
      this.uploadPercent = 0
      try {
        const provider = this.stsToken?.provider
        if (provider === 'local') {
          const exifData = await extractExif(file)
          this.uploadPercent = 50
          const res = await uploadFile(file, {
            name: file.name,
            size: file.size,
            mime: file.type,
            ...exifData,
          }, appId)
          const info: FileInfo = (res as any).data ?? res
          this.files.unshift(info)
          this.uploadPercent = 100
          return info
        }
        if (provider === 'cos') {
          if (!this.cosClient) await this.initStorage(appId)
          return await this.uploadToCOS(file)
        }
        if (!this.ossClient) await this.initStorage(appId)
        return await this.uploadToOSS(file)
      } finally {
        setTimeout(() => {
          this.uploading = false
          this.uploadPercent = 0
        }, 600)
      }
    },

    async uploadToOSS(file: File): Promise<FileInfo> {
      // 并行提取 EXIF 和上传文件
      const filePath = uploadPath(this.stsToken?.dir ?? '', file.name)
      const [, exifData] = await Promise.all([
        this.ossClient!.put(filePath, file),
        extractExif(file),
      ])
      this.uploadPercent = 95
      return await this.saveUploadedFile(file, filePath, exifData)
    },

    async uploadToCOS(file: File): Promise<FileInfo> {
      const t = this.stsToken!
      const filePath = uploadPath(t.dir ?? '', file.name)
      const exifPromise = extractExif(file)
      await new Promise<void>((resolve, reject) => {
        this.cosClient!.putObject({
          Bucket: t.bucket,
          Region: t.region,
          Key: filePath,
          Body: file,
          onProgress: (progressData: any) => {
            this.uploadPercent = Math.min(90, Math.round((progressData.percent || 0) * 90))
          },
        }, (err: Error | null) => {
          if (err) reject(err)
          else resolve()
        })
      })
      const exifData = await exifPromise
      this.uploadPercent = 95
      return await this.saveUploadedFile(file, filePath, exifData)
    },

    async saveUploadedFile(file: File, filePath: string, exifData: Partial<FileParam>): Promise<FileInfo> {
      const params: FileParam = {
        path: filePath,
        name: file.name,
        size: file.size,
        mime: file.type,
        ...exifData,
      }
      const res = await saveFile(params)
      const info: FileInfo = (res as any).data ?? res
      this.files.unshift(info)
      this.uploadPercent = 100
      return info
    },

    async fetchFiles() {
      const res = await getFileList()
      const files = (res as any).data ?? res
      this.files = files.sort((a: any, b: any) =>
        new Date(b.created ?? 0).getTime() - new Date(a.created ?? 0).getTime()
      )
    },

    async remove(key: string) {
      await deleteFile(key)
      this.files = this.files.filter(f => f.key !== key)
    },
  },
})

export default useFileStore

function uploadPath(dir: string, fileName: string) {
  const prefix = dir.replace(/^\/+|\/+$/g, '')
  const name = `${Date.now()}_${fileName}`
  return prefix ? `${prefix}/${name}` : name
}
