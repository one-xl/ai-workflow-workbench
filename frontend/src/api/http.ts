import axios from 'axios'
import type { ApiResponse } from '../types'

export const http = axios.create({
  baseURL: import.meta.env.VITE_API_BASE ? `${import.meta.env.VITE_API_BASE}/api` : '/api',
  timeout: 120000
})

http.interceptors.request.use(config => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

http.interceptors.response.use(
  res => res,
  err => {
    if (err.response?.status === 401) {
      localStorage.removeItem('token')
      if (!window.location.pathname.startsWith('/login')) {
        window.location.href = '/login'
      }
    }
    return Promise.reject(err)
  }
)

export async function unwrap<T>(promise: Promise<{ data: ApiResponse<T> }>) {
  const res = await promise
  const payload = res.data as ApiResponse<T> | T
  if (payload && typeof payload === 'object' && 'data' in payload && 'code' in payload) {
    return (payload as ApiResponse<T>).data
  }
  return payload as T
}
