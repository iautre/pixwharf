import { defineStore } from 'pinia'
import { getAppList } from '@/api/app'
import type { AppInfo } from '@/types/app'

interface AppState {
  apps: AppInfo[]
  selectedAppId: number | null
  loaded: boolean
}

export const useAppStore = defineStore('app', {
  state: (): AppState => ({
    apps: [],
    selectedAppId: null,
    loaded: false,
  }),
  getters: {
    defaultApp(state): AppInfo | undefined {
      return state.apps.find(a => a.main)
    },
    selectedApp(state): AppInfo | undefined {
      if (state.selectedAppId === null) return state.apps.find(a => a.main)
      return state.apps.find(a => a.id === state.selectedAppId)
    },
  },
  actions: {
    async fetchApps() {
      try {
        const res = await getAppList()
        const list: AppInfo[] = ((res as any).data ?? res) || []
        this.apps = [...list.filter(a => a.main), ...list.filter(a => !a.main)]
        this.loaded = true
      } catch { /**/ }
    },
    selectApp(id: number | null) {
      this.selectedAppId = id
    },
  },
})
