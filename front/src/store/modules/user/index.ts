import { defineStore } from 'pinia'
import { getProfile } from '@/api/account'
import { deleteSession } from '@/api/user'
import { GROUP_ADMIN } from '@/types/account'
import { TOKEN_KEY } from '@/common/constant'

interface UserState {
  token: string
  nickname: string
  userId: number
  /** ADMIN / DEFAULT，来自 /api/v1/users/me */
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
    async logout() {
      // 新版 auth 提供 DELETE /sessions/current，退出时真正撤销 token，
      // 而不只是清前端本地状态。失败也要清本地，避免用户卡在登录态。
      try {
        await deleteSession()
      } catch {
        /* 忽略：本地状态仍需清理 */
      }
      this.token = ''
      this.nickname = ''
      this.userId = 0
      this.group = ''
      localStorage.removeItem(TOKEN_KEY)
    },
  },
})

export default useUserStore
