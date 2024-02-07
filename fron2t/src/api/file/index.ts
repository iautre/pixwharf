import axios from 'axios'
import { FileInfo, FileParam,  } from '@/types/file'

// 获取临时上传文件sts
export async function saveFile(data:FileParam) {
    return axios.post<FileInfo>(`/api/files/sts`,data)
}
