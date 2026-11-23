/** 第三方登录方式（管理侧视图，密钥只回是否已配置） */
export interface IdentityProvider {
  id: number
  name: string
  label: string
  issuer: string
  client_id: string
  secret_set: boolean
  scopes: string
  auto_register: boolean
  enabled: boolean
  callback_url: string
  created: string
  updated: string
}

export interface ProviderParams {
  /** 创建后不可修改，登录身份里存的就是它 */
  name?: string
  label: string
  issuer: string
  client_id: string
  /** 编辑时留空表示保持原值 */
  client_secret?: string
  scopes?: string
  auto_register?: boolean
  enabled?: boolean
}
