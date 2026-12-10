import axios from 'axios'
import type { AxiosResponse, InternalAxiosRequestConfig } from 'axios'
import { toast } from '@/composables/useToast'
import { TOKEN_KEY } from '@/common/constant'
import { requireLogin } from '@/composables/useLoginModal'

axios.defaults.baseURL = ''

/** 给 reject 出来的 error 挂一个可读文案，调用方无需再自己解析响应结构 */
export interface FriendlyError extends Error {
  friendlyMessage: string
  status?: number
}

/**
 * 从 gowk 的响应体里取错误文案。
 * 后端统一是 {success, code, message, data}，历史字段 error/msg 一并兜住。
 */
function pickMessage(payload: any, fallback: string): string {
  if (!payload || typeof payload !== 'object') return fallback
  return payload.message || payload.error || payload.msg || fallback
}

function friendly(error: any, fallback: string): FriendlyError {
  const status = error?.response?.status
  const payload = error?.response?.data
  const msg = pickMessage(payload, '')
  const err = error instanceof Error ? error : new Error(msg || fallback)
  const result = err as FriendlyError
  result.friendlyMessage = msg || (error?.code === 'ERR_NETWORK' ? '网络异常，无法连接服务' : fallback)
  result.status = status
  return result
}

axios.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = localStorage.getItem(TOKEN_KEY)
    if (token) {
      config.headers['Authorization'] = `Bearer ${token}`
    }
    return config
  },
  (error) => Promise.reject(error)
)

// 防止多个 401 同时触发多个弹层
let isLoggingIn = false
let loginPromise: Promise<string> | null = null

axios.interceptors.response.use(
  (response: AxiosResponse<any>) => {
    const { data, status, config } = response
    // 204 无响应体；blob 响应要保留原生 response 给调用方读取流。
    if (status === 204 || (config.responseType === 'blob' && status === 200)) return response
    const res = data
    if (!res || typeof res !== 'object' || res.code !== 0) {
      const msg = pickMessage(res, '请求出错')
      toast.error(msg)
      const err = friendly({ response: { data: res, status } }, msg)
      return Promise.reject(err)
    }
    return res
  },
  async (error) => {
    const url: string = error?.config?.url ?? ''
    // 登录/验证码接口的失败由调用方就地展示，不弹 toast、不触发重新登录
    const isAuthPath = ['/api/v1/sessions', '/api/v1/verification-codes', '/api/v1/registrations']
      .some((path) => url.includes(path)) || url.includes('/api/auth/')

    if (error?.response?.status === 401 && !isAuthPath) {
      // 只弹一次弹层，多个并发 401 共用同一个 promise
      if (!isLoggingIn) {
        isLoggingIn = true
        loginPromise = requireLogin().finally(() => {
          isLoggingIn = false
          loginPromise = null
        })
      }

      try {
        const newToken = await loginPromise!
        // 用新 token 重试原请求
        const config = error.config
        config.headers['Authorization'] = `Bearer ${newToken}`
        return axios(config)
      } catch {
        return Promise.reject(friendly(error, '请求失败'))
      }
    }

    const err = friendly(error, isAuthPath ? '操作失败，请重试' : '请求错误')
    if (!isAuthPath) toast.error(err.friendlyMessage)
    return Promise.reject(err)
  }
)
