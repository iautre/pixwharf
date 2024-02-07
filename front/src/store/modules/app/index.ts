import { defineStore } from 'pinia'

interface AppState {
    list?: Array<string>
}

const useAppStore = defineStore({
  id: 'app',
  state: (): AppState => ({
    list: undefined
  }),
  getters: {
   
  },
  actions: {
   
  },
})
export default useAppStore