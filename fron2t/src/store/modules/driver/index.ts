import { defineStore } from 'pinia'
import {STSToken} from '@/types/driver'
import {getStsToken} from '@/api/driver'
interface DriverState {
    STSToken?: STSToken
}

const useDriverStore = defineStore({
  id: 'driver',
  state: (): DriverState => ({
    STSToken: undefined
  }),
  getters: {
    STSToken():STSToken{
        return this.STSToken
    }
  },
  actions: {
    async getSTSToken():Promise<STSToken>{
        if (this.STSToken){
            return this.STSToken
        }
        const res = await getStsToken()
        this.$patch({
            STSToken: res.data
        })
        return res.data
    }
  },
})
export default useDriverStore