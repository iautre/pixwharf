import axios from 'axios'
import type { IdentityProvider, ProviderParams } from '@/types/provider'

export function listProviders() {
  return axios.get<IdentityProvider[]>('/api/auth/admin/identity-providers')
}

export function createProvider(data: ProviderParams) {
  return axios.post<IdentityProvider>('/api/auth/admin/identity-providers', data)
}

export function updateProvider(id: number, data: ProviderParams) {
  return axios.put<IdentityProvider>(`/api/auth/admin/identity-providers/${id}`, data)
}

export function deleteProvider(id: number) {
  return axios.delete(`/api/auth/admin/identity-providers/${id}`)
}
