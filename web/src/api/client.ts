import axios from 'axios'
import type { HealthResponse, SearchResponse, GenerateResponse, ChannelsResponse, LoginResponse } from '@/types'

const api = axios.create({
  baseURL: '/api/v1',
  timeout: 30000,
})

/** 设置 API Key */
export function setApiKey(key: string) {
  api.defaults.headers.common['X-API-Key'] = key
}

/** 清除 API Key */
export function clearApiKey() {
  delete api.defaults.headers.common['X-API-Key']
}

/** 用户登录，返回 JWT token */
export async function login(username: string, password: string): Promise<LoginResponse> {
  const { data } = await api.post<LoginResponse>('/auth/login', { username, password })
  // 登录成功后自动设置 token
  api.defaults.headers.common['Authorization'] = `Bearer ${data.token}`
  return data
}

/** 设置 JWT token（从 localStorage 恢复） */
export function setToken(token: string) {
  api.defaults.headers.common['Authorization'] = `Bearer ${token}`
}

/** 清除认证信息 */
export function clearAuth() {
  delete api.defaults.headers.common['Authorization']
  delete api.defaults.headers.common['X-API-Key']
}

/** 获取可用渠道列表 */
export async function fetchChannels(): Promise<ChannelsResponse> {
  const { data } = await api.get<ChannelsResponse>('/channels')
  return data
}

/** 健康检查 */
export async function checkHealth(): Promise<HealthResponse> {
  const { data } = await api.get<HealthResponse>('/health')
  return data
}

/** 搜索媒体资源 */
export async function searchMedia(
  channel: string,
  mediaType: string,
  query: string,
  page = 1,
  perPage = 20,
  extraParams?: Record<string, any>,
): Promise<SearchResponse> {
  const params: Record<string, any> = { channel, media_type: mediaType, query, page, per_page: perPage }
  if (extraParams) {
    for (const [k, v] of Object.entries(extraParams)) {
      if (v !== '' && v !== false && v !== null && v !== undefined) {
        params[k] = v
      }
    }
  }
  const { data } = await api.get<SearchResponse>('/media/search', { params })
  return data
}

/** 生成媒体内容 */
export async function generateMedia(params: {
  channel: string
  media_type: string
  query: string
  [key: string]: any
}): Promise<GenerateResponse> {
  const { data } = await api.post<GenerateResponse>('/media/generate', params)
  return data
}
