import { defineStore } from 'pinia'
import { login } from '@/api/user'
import { getProfile } from '@/api/account'
import { GROUP_ADMIN } from '@/types/account'
import type { LoginParams } from '@/types/user'
import { TOKEN_KEY } from '@/common/constant'

interface UserState {
  token: string
  nickname: string
  userId: number
  /** ADMIN / DEFAULT，来自 /api/auth/user/info */
  group: string
}

export const useUserStore = defineStore('user', {
  state: (): UserState => ({
    token: localStorage.getItem(TOKEN_KEY) ?? '',
    nickname: '',
    userId: 0,
    group: '',
  }),
  getters: {
    isLoggedIn: (state) => !!state.token,
    isAdmin: (state) => state.group === GROUP_ADMIN,
  },
  actions: {
    async login(params: LoginParams) {
      const res = await login(params)
      const { token, nickname, userId } = (res as any).data ?? res
      this.token = token
      this.nickname = nickname
      this.userId = userId
      localStorage.setItem(TOKEN_KEY, token)
      // 角色决定侧栏是否显示管理项，登录后补一次
      await this.fetchProfile()
    },
    /** 拉当前用户资料；失败不抛出，只影响管理入口是否显示 */
    async fetchProfile() {
      if (!this.token) return
      try {
        const res: any = await getProfile()
        const p = res?.data ?? res
        if (!p) return
        this.userId = p.id ?? this.userId
        this.nickname = p.nickname || p.email || p.phone || this.nickname
        this.group = p.group ?? ''
      } catch {
        /* 401 由拦截器处理 */
      }
    },
    logout() {
      this.token = ''
      this.nickname = ''
      this.userId = 0
      this.group = ''
      localStorage.removeItem(TOKEN_KEY)
    },
  },
})

export default useUserStore
