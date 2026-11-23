import axios from 'axios'
import type { LoginInfo } from '@/types/user'

/**
 * 动态验证码（TOTP）登录：账号 + authenticator 应用算出的 6 位码。
 * auth 的 /login 走的就是 OTP 校验，不依赖邮件通道。
 */
export function loginWithOTP(account: string, code: string) {
  return axios.post<LoginInfo>('/api/auth/login', { account, code })
}

/**
 * 邮箱验证码登录：先调 sendVerificationCode 收码，再提交。
 * 依赖 SMTP 配置，未配置时发码会报「尚未配置发送通道」。
 */
export function loginWithEmailCode(target: string, code: string) {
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

/**
 * 第三方登录按钮列表（无配置时后端返回空，调用方按空数组处理）。
 * 注意：auth 的 federated 路由挂在根路径，不带 /api/auth 前缀
 * （回调地址要跟 provider 后台登记的一致，不能跟着 API 前缀走）。
 */
export function getFederatedProviders() {
  return axios.get<Array<{ name: string; label: string }>>('/federated/providers')
}

/** 跳转第三方 OIDC 登录 */
export function federatedLoginUrl(name: string, returnTo = '') {
  const base = `/federated/${encodeURIComponent(name)}/login`
  return returnTo ? `${base}?return_to=${encodeURIComponent(returnTo)}` : base
}
