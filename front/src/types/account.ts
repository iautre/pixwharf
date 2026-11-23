/** 用户管理列表的一行 */
export interface AdminUser {
  id: number
  email: string
  phone: string
  nickname: string
  group: string
  enabled: boolean
  last_login_at: string
  created: string
}

export interface UserListResult {
  items: AdminUser[]
  total: number
}

export interface UpdateUserParams {
  enabled?: boolean
  group?: string
}

/** 当前登录用户自己的资料 */
export interface ProfileInfo {
  id: number
  phone: string
  email: string
  nickname: string
  group: string
  avatar: string
  is_verified: boolean
  enabled: boolean
  last_login_at: string
  created: string
}

export const GROUP_ADMIN = 'ADMIN'
export const GROUP_DEFAULT = 'DEFAULT'
