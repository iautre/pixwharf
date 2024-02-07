import { defineStore } from 'pinia'
import { login } from '@/api/user'
import { LoginParams } from '@/types/user'
import {TOKEN_KEY} from '@/common/constant'
interface UserState {
  token?: string,
  name?: string,
  avatar?: string,
  loginVisible: boolean,
  loginLoading: boolean,
}
const useUserStore = defineStore({
  id: 'user',
  state: (): UserState => ({
    // token: Storage.get('token', null),
    token: undefined,
    name: '张三',
    avatar: '111',
    loginVisible: false,
    loginLoading: false
  }),
  getters: {
    token(): string {
      debugger
      return this.token || localStorage.getItem(TOKEN_KEY) as string
    },
    getAvatar(): string {
      return this.avatar || ''
    },
    getName(): string {
      return this.name || ''
    },
  },
  actions: {
    // 清空token及用户信息
    resetToken() {
      // this.avatar = this.token = this.name = ''
      this.$patch({
        token: undefined,
        name: undefined,
        avatar: undefined
      })
      localStorage.removeItem(TOKEN_KEY)
    },
    // 登录成功保存token
    setToken(token: string) {
      this.$patch({
        token: token ?? undefined
      })
      localStorage.setItem(TOKEN_KEY, token)
    },
    // 获取用户信息
    GetInfo() {
      // const { data } = await getInfo(this.token)
      // console.log(data, 'dataStore');

    },
    checkLogin() {
      if (this.token === null) {
        this.loginShow()
      }
    },
    loginShow() {
      this.loginVisible = true
    },
    loginCancel() {
      this.loginVisible = false
    },
    async login(e: LoginParams) {
      const loginInfo = await login(e)
      debugger
      this.setToken(loginInfo.data.token)
    },
    // 登出
    async LogOut() {
      this.resetToken()
    },
  },
})
export default useUserStore