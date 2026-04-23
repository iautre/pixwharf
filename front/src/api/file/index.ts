import axios from 'axios'
import type { FileParam, FileInfo } from '@/types/file'

export function getSTS(key: string) {
  return axios.get<any>(`/api/file/sts`, { params: { key } })
}

export function saveFile(data: FileParam) {
  return axios.post<FileInfo>('/api/file/sts', data)
}

export function getFileList() {
  return axios.get<FileInfo[]>('/api/file')
}

export function deleteFile(key: string) {
  return axios.delete(`/api/file/${key}`)
}

export function updateFileMeta(key: string, data: { remark: string; tags: string[] }) {
  return axios.put(`/api/file/${key}`, data)
}

export function aiRecognizeFile(key: string) {
  return axios.post<{ tags: string[]; remark: string }>(`/api/file/${key}/ai`)
}
