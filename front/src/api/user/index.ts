import axios from 'axios'
import type { LoginParams, LoginInfo } from '@/types/user'

export function login(data: LoginParams) {
  return axios.post<LoginInfo>('/api/auth/login', data)
}

export function getUserInfo() {
  return axios.get('/api/user')
}
