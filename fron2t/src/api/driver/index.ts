import axios from 'axios'
import { STSToken } from '@/types/driver'

// 获取临时上传文件sts
export async function getStsToken() {
    return axios.get<STSToken>(`/api/files/sts`)
}
