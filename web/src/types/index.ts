/** 资源条目 */
export interface ResourceItem {
  file_ref: FileRef
  source_id?: string
  title?: string
  thumbnail_ref?: FileRef | null
  metadata?: Record<string, any>
}

/** 文件引用 */
export interface FileRef {
  id: string
  uri: string
  type: string // "image" | "audio" | "video"
}

/** 搜索响应 */
export interface SearchResponse {
  items: ResourceItem[]
  total: number
  next_page_token?: string
}

/** 生成响应 */
export interface GenerateResponse {
  items: ResourceItem[]
  total: number
}

/** 健康检查响应 */
export interface HealthResponse {
  status: string
  version: string
  time: string
}

/** 渠道选项 */
export interface ChannelOption {
  name: string
  label: string
  actions?: string[]
  media_types?: string[]
  params?: ParamDef[]
}

/** 自定义参数定义 */
export interface ParamDef {
  name: string
  label: string
  type: string        // string / number / boolean / select
  required?: boolean
  default?: any
  options?: string[]
  description?: string
}

/** 渠道列表响应 */
export interface ChannelsResponse {
  channels: ChannelOption[]
}

/** 登录响应 */
export interface LoginResponse {
  token: string
  username: string
  is_admin: boolean
}

/** 媒体类型选项 */
export const MEDIA_TYPES = [
  { label: '图片', value: 'image' },
  { label: '音频', value: 'audio' },
  { label: '视频', value: 'video' },
] as const

/** 构建资源访问 URL */
export function getMediaUrl(type: string, id: string): string {
  return `/media/${type}/${id}`
}
