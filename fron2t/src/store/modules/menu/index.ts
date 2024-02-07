import { defineStore } from 'pinia'

export interface MenuState {
    currentKey: string,
  }

const useMenuStore = defineStore({
  id: 'menu',
  state: (): MenuState => ({
    currentKey: 'home',
  }),
  getters: {
    getCurrentKey(): string {
      return this.currentKey
    },
  },
  actions: {
    // 切换菜单
    changeMenu(key:string) {
      this.currentKey = key
    },
  },
})
export default useMenuStore