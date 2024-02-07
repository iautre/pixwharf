import axios from 'axios'
import type { AxiosResponse } from 'axios'
import { Message } from '@arco-design/web-vue'
import useUserStore from '@/store/modules/user'
import { HttpResponse } from '@/types/common'
import router from '@/router'
import {TOKEN_KEY} from '@/common/constant'

axios.defaults.baseURL = import.meta.env.API_BASE_URL || 'http://localhost'

axios.interceptors.request.use(
  (config: any) => {
    debugger
    const userStore = useUserStore()
    config.headers[TOKEN_KEY] = userStore.token
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
)
// add response interceptors
axios.interceptors.response.use(
  (response: AxiosResponse<HttpResponse<any>, any>) => {
    const { data, status, config } = response
    const res = data;
    if (config.responseType === 'blob' && status === 200) {
      return response;
    }
    if (res.code != 0){
        Message.error({
          content: res.msg || 'Error',
          duration: 5 * 1000,
        })
      return Promise.reject(new Error(res.msg || '发生意外错误了'))
    }
    return res as any;
  },
  (error) => {
    if ([401].includes(error?.response?.status)) {
        const userStore = useUserStore()
        userStore.resetToken()
        Message.error({
            content: '您的登录信息已过期，请重新登录',
            duration: 5 * 1000,
        })
        router.push({ name: 'login' })
    } else {
      Message.error({
        content: error.message || '请求错误',
        duration: 5 * 1000,
      })
    }
    return Promise.reject(error)
  }
)
