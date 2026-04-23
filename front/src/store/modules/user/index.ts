import { defineStore } from 'pinia'
import { login } from '@/api/user'
import type { LoginParams } from '@/types/user'
import { TOKEN_KEY } from '@/common/constant'

interface UserState {
  token: string
  nickname: string
  userId: number
}

export const useUserStore = defineStore('user', {
  state: (): UserState => ({
    token: localStorage.getItem(TOKEN_KEY) ?? '',
    nickname: '',
    userId: 0,
  }),
  getters: {
    isLoggedIn: (state) => !!state.token,
  },
  actions: {
    async login(params: LoginParams) {
      const res = await login(params)
      const { token, nickname, userId } = (res as any).data ?? res
      this.token = token
      this.nickname = nickname
      this.userId = userId
      localStorage.setItem(TOKEN_KEY, token)
    },
    logout() {
      this.token = ''
      this.nickname = ''
      this.userId = 0
      localStorage.removeItem(TOKEN_KEY)
    },
  },
})

export default useUserStore
