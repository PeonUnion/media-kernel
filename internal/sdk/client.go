package sdk

import "context"

// ============================================================
// Service 是 Media Kernel 的统一业务接口。
//
// 该接口由以下三者共享，确保行为一致性：
//   1. SDK HTTP 客户端（cli / 外部调用）
//   2. Router HTTP Handler（REST API 端点）
//   3. MCP 工具调用
// ============================================================

// Service 定义系统核心业务操作。
type Service interface {
	// Search 搜索多媒体资源。
	Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error)

	// Generate 生成多媒体内容。
	Generate(ctx context.Context, req *GenerateRequest) (*GenerateResponse, error)

	// Login 用户密码登录，返回 JWT token。
	Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error)

	// Health 健康检查。
	Health(ctx context.Context) (*HealthResponse, error)

	// Channels 获取可用渠道列表。
	Channels(ctx context.Context) (*ChannelsResponse, error)

	// CreateAPIKey 创建 API Key（需管理员权限）。
	CreateAPIKey(ctx context.Context, req *CreateAPIKeyRequest) (*CreateAPIKeyResponse, error)

	// ListAPIKeys 列出当前用户的 API Key。
	ListAPIKeys(ctx context.Context) (*ListAPIKeysResponse, error)

	// ChangePassword 修改当前用户密码。
	ChangePassword(ctx context.Context, req *ChangePasswordRequest) (*ChangePasswordResponse, error)
}

// Client SDK 客户端接口（继承 Service + 认证管理）。
type Client interface {
	Service

	// SetAPIKey 设置 API Key（替代 JWT 认证）。
	SetAPIKey(key string)

	// SetToken 设置 JWT token。
	SetToken(token string)

	// GetFileURL 构建资源访问 URL。
	GetFileURL(fileID, mediaType string) string
}
