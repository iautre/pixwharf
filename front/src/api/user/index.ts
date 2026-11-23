import axios from 'axios'
import type { LoginInfo } from '@/types/user'

/**
 * 手机号/邮箱 + 动态验证码登录（auth 的「动态验证码」页同款）。
 * 账号不存在且后台开启自动注册时会顺带建号。
 */
export function codeLogin(target: string, code: string) {
  return axios.post<LoginInfo>('/api/auth/login/code', { target, code })
}

/** 显式用验证码注册；邮箱已占用时返回 400 */
export function registerWithCode(target: string, code: string) {
  return axios.post<LoginInfo>('/api/auth/register/code', { target, code })
}

/** 下发一次性验证码，purpose 取 login / register / verify_email */
export function sendVerificationCode(target: string, purpose = 'login') {
  return axios.post('/api/auth/verification/send', { target, purpose })
}

/** 第三方登录按钮列表（无配置时返回空数组） */
export function getFederatedProviders() {
  return axios.get<Array<{ name: string; label: string }>>('/api/auth/federated/providers')
}

/** 跳转第三方 OIDC 登录 */
export function federatedLoginUrl(name: string, returnTo = '') {
  const base = `/api/auth/federated/${encodeURIComponent(name)}/login`
  return returnTo ? `${base}?return_to=${encodeURIComponent(returnTo)}` : base
}
