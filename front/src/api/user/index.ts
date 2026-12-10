import axios from 'axios'
import type { LoginInfo } from '@/types/user'

const API = '/api/v1'

/** 创建会话：account+code 走 TOTP，target+code 走邮箱验证码 */
export function loginWithOTP(account: string, code: string) {
  return axios.post<LoginInfo>(`${API}/sessions`, { account, code })
}

export function loginWithCode(target: string, code: string) {
  return axios.post<LoginInfo>(`${API}/sessions`, { target, code })
}

/** 兼容旧调用方 */
export const loginWithEmailCode = loginWithCode

export function registerWithCode(target: string, code: string) {
  return axios.post<LoginInfo>(`${API}/registrations`, { target, code })
}

export function sendVerificationCode(target: string, purpose = 'login') {
  return axios.post(`${API}/verification-codes`, { target, purpose })
}

/** 第三方登录方式由 auth 的应用 API 提供，登录/回调仍在根路径 */
export function getFederatedProviders() {
  return axios.get<{ items: Array<{ name: string; label: string }>; total: number }>(`${API}/federated-providers`)
}

export function getCurrentSession() {
  return axios.get(`${API}/sessions/current`)
}

/** 第三方登录入口固定根路径，跟随 provider 后台登记地址 */
export function federatedLoginUrl(name: string, returnTo = '') {
  const base = `/federated/${encodeURIComponent(name)}/login`
  return returnTo ? `${base}?return_to=${encodeURIComponent(returnTo)}` : base
}

export function deleteSession() {
  return axios.delete(`${API}/sessions/current`)
}
