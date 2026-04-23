import axios from 'axios'
import type { AxiosResponse, InternalAxiosRequestConfig } from 'axios'
import { toast } from '@/composables/useToast'
import { TOKEN_KEY } from '@/common/constant'
import { requireLogin } from '@/composables/useLoginModal'

axios.defaults.baseURL = ''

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
    if (config.responseType === 'blob' && status === 200) return response
    const res = data
    if (res.code !== 0) {
      const msg = res.error || res.msg || '请求出错'
      toast.error(msg)
      return Promise.reject(new Error(msg))
    }
    return res
  },
  async (error) => {
    if (error?.response?.status === 401) {
      // 登录接口本身 401 不重试，直接报错
      if (error.config?.url?.includes('/api/auth/login')) {
        return Promise.reject(error)
      }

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
        return Promise.reject(error)
      }
    }

    const msg = error?.response?.data?.error || error.message || '请求错误'
    toast.error(msg)
    return Promise.reject(error)
  }
)
