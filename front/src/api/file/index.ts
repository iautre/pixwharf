import axios from 'axios'
import type { FileParam, FileInfo, FileListResult } from '@/types/file'

export function getSTS(_key?: string) {
  return axios.get<any>('/api/sts-tokens')
}

export function saveFile(data: FileParam) {
  return axios.post<FileInfo>('/api/files', data)
}

export function uploadFile(file: File, data: Partial<FileParam>, appId: number | null = null) {
  const form = new FormData()
  form.append('file', file)
  Object.entries(data).forEach(([key, value]) => {
    if (value !== undefined && value !== null && value !== '') {
      form.append(key, String(value))
    }
  })
  return axios.post<FileInfo>('/api/files', form, {
    params: appId ? { appId } : undefined,
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

/** 从远程 URL 导入文件（粘贴 URL / 从网页复制图片），由服务端下载避免 CORS。 */
export function importFileFromUrl(url: string, name?: string) {
  return axios.post<FileInfo>('/api/file-imports', { url, name })
}

export function getFileList(params: { page?: number; size?: number; q?: string; tag?: string } = {}) {
  return axios.get<FileListResult>('/api/files', { params })
}

export function deleteFile(key: string) {
  return axios.delete(`/api/files/${key}`)
}

export function updateFileMeta(key: string, data: { remark: string; tags: string[] }) {
  return axios.patch(`/api/files/${key}`, data)
}

export function aiRecognizeFile(key: string) {
  return axios.post<{ tags: string[]; remark: string }>(`/api/files/${key}/ai-suggestions`)
}
