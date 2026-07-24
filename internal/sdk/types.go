package sdk

// ============================================================
// 共享类型定义 —— SDK 与 HTTP API 使用同一套结构体，
// 确保 CLI、Web 前端、外部调用三者的接口行为一致。
// ============================================================

// SearchRequest 搜索请求参数。
type SearchRequest struct {
	Channel   string `json:"channel"`
	MediaType string `json:"media_type"` // image / audio / video
	Query     string `json:"query"`
	Page      int    `json:"page,omitempty"`
	PerPage   int    `json:"per_page,omitempty"`
}

// GenerateRequest 生成请求参数。
type GenerateRequest struct {
	Channel   string         `json:"channel"`
	MediaType string         `json:"media_type"`
	Prompt    string         `json:"query"`
	Params    map[string]any `json:"params,omitempty"`
}

// ResourceItem 资源条目（与 plugin.ResourceItem 同构）。
type ResourceItem struct {
	FileRef      FileRef        `json:"file_ref"`
	SourceID     string         `json:"source_id,omitempty"`
	Title        string         `json:"title,omitempty"`
	ThumbnailRef *FileRef       `json:"thumbnail_ref,omitempty"`
	Metadata     map[string]any `json:"metadata,omitempty"`
}

// FileRef 文件引用。
type FileRef struct {
	ID   string `json:"id"`
	URI  string `json:"uri"`
	Type string `json:"type"` // image / audio / video
}

// SearchResponse 搜索响应。
type SearchResponse struct {
	Items         []ResourceItem `json:"items,omitempty"`
	Total         int64          `json:"total,omitempty"`
	NextPageToken string         `json:"next_page_token,omitempty"`
}

// GenerateResponse 生成响应。
type GenerateResponse struct {
	Items         []ResourceItem `json:"items,omitempty"`
	Total         int64          `json:"total,omitempty"`
	NextPageToken string         `json:"next_page_token,omitempty"`
}

// LoginRequest 登录请求。
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse 登录响应。
type LoginResponse struct {
	Token    string `json:"token"`
	Username string `json:"username"`
	IsAdmin  bool   `json:"is_admin"`
}

// HealthResponse 健康检查响应。
type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
	Time    string `json:"time"`
}

// ChannelInfo 渠道信息。
type ChannelInfo struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

// ChannelsResponse 渠道列表响应。
type ChannelsResponse struct {
	Channels []ChannelInfo `json:"channels"`
}

// CreateAPIKeyRequest 创建 API Key 请求。
type CreateAPIKeyRequest struct {
	Description string `json:"description,omitempty"`
}

// CreateAPIKeyResponse 创建 API Key 响应。
type CreateAPIKeyResponse struct {
	APIKey      string `json:"api_key"`
	Description string `json:"description,omitempty"`
}

// APIKeyInfo API Key 信息（列表用，不返回明文）。
type APIKeyInfo struct {
	ID          uint   `json:"id"`
	Description string `json:"description,omitempty"`
	CreatedAt   string `json:"created_at"`
}

// ListAPIKeysResponse API Key 列表响应。
type ListAPIKeysResponse struct {
	APIKeys []APIKeyInfo `json:"api_keys"`
}

// ChangePasswordRequest 修改密码请求。
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

// ChangePasswordResponse 修改密码响应。
type ChangePasswordResponse struct {
	Message string `json:"message"`
}

// ErrorResponse API 错误响应。
type ErrorResponse struct {
	Error string `json:"error"`
}

// MediaTypeList 支持的媒体类型。
var MediaTypeList = []string{"image", "audio", "video"}

// GetFileURL 根据 FileRef 构建资源访问 URL。
func GetFileURL(fileID, mediaType string) string {
	return "/media/" + mediaType + "/" + fileID
}
