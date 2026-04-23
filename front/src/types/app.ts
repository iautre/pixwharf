export interface AppInfo {
  id: number
  name: string
  dir: string
  key: string
  description: string
  status: number
  driverId: number
  main: boolean
  created?: string
}

export interface AddAppParams {
  name: string
  description: string
  dir: string
  driverId: number
}

export interface UpdateAppParams {
  driverId: number
  dir: string
  description: string
}
