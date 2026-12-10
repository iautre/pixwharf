import axios from 'axios'
import type { IdentityProvider, ProviderParams } from '@/types/provider'

const API = '/api/v1'

export function listProviders() {
  return axios.get<{ items: IdentityProvider[]; total: number }>(`${API}/identity-providers`)
}

export function createProvider(data: ProviderParams) {
  return axios.post<IdentityProvider>(`${API}/identity-providers`, data)
}

export function updateProvider(id: number, data: ProviderParams) {
  return axios.patch<IdentityProvider>(`${API}/identity-providers/${id}`, data)
}

export function deleteProvider(id: number) {
  return axios.delete(`${API}/identity-providers/${id}`)
}
