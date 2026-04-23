export interface LoginParams {
  account: string
  code: string
}

export interface LoginInfo {
  token: string
  userId: number
  nickname: string
}
