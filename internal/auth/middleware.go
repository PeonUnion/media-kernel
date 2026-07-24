package auth

import (
	"context"
	"net/http"
	"strings"
)

// 上下文键类型。
type contextKey string

const (
	// ContextKeyUserID 上下文中的用户 ID 键。
	ContextKeyUserID contextKey = "user_id"
	// ContextKeyAPIKeyID 上下文中的 API Key ID 键。
	ContextKeyAPIKeyID contextKey = "api_key_id"
	// ContextKeyUsername 上下文中的用户名键。
	ContextKeyUsername contextKey = "username"
	// ContextKeyIsAdmin 上下文中的管理员标记键。
	ContextKeyIsAdmin contextKey = "is_admin"
)

// Middleware HTTP 认证中间件。
type Middleware struct {
	authManager *Manager
	jwtSecret   string
}

// NewMiddleware 创建认证中间件。
func NewMiddleware(authManager *Manager, jwtSecret string) *Middleware {
	return &Middleware{
		authManager: authManager,
		jwtSecret:   jwtSecret,
	}
}

// AuthenticateAPIKey HTTP 中间件：先试 API Key，再试 JWT Bearer token。
func (m *Middleware) AuthenticateAPIKey(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 尝试 API Key
		if apiKey := extractAPIKey(r); apiKey != "" {
			ak, err := m.authManager.ValidateAPIKey(apiKey)
			if err == nil {
				ctx := context.WithValue(r.Context(), ContextKeyUserID, ak.UserID)
				ctx = context.WithValue(ctx, ContextKeyAPIKeyID, ak.ID)
				next(w, r.WithContext(ctx))
				return
			}
		}

		// 尝试 JWT Bearer token
		if token := extractBearerToken(r); token != "" {
			claims, err := ValidateToken(token, m.jwtSecret)
			if err == nil {
				ctx := context.WithValue(r.Context(), ContextKeyUserID, claims.UserID)
				ctx = context.WithValue(ctx, ContextKeyUsername, claims.Username)
				ctx = context.WithValue(ctx, ContextKeyIsAdmin, claims.IsAdmin)
				next(w, r.WithContext(ctx))
				return
			}
		}

		// 均失败
		hasAuth := extractAPIKey(r) != "" || extractBearerToken(r) != ""
		if hasAuth {
			http.Error(w, `{"error":"认证失败，API Key 或 Token 无效"}`, http.StatusUnauthorized)
		} else {
			http.Error(w, `{"error":"请提供认证信息：X-API-Key 请求头，或 Authorization: Bearer <token>"}`, http.StatusUnauthorized)
		}
	}
}

// OptionalAuth 可选的认证中间件。
func (m *Middleware) OptionalAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if apiKey := extractAPIKey(r); apiKey != "" {
			if ak, err := m.authManager.ValidateAPIKey(apiKey); err == nil {
				ctx := context.WithValue(r.Context(), ContextKeyUserID, ak.UserID)
				ctx = context.WithValue(ctx, ContextKeyAPIKeyID, ak.ID)
				next(w, r.WithContext(ctx))
				return
			}
		}
		if token := extractBearerToken(r); token != "" {
			if claims, err := ValidateToken(token, m.jwtSecret); err == nil {
				ctx := context.WithValue(r.Context(), ContextKeyUserID, claims.UserID)
				ctx = context.WithValue(ctx, ContextKeyUsername, claims.Username)
				ctx = context.WithValue(ctx, ContextKeyIsAdmin, claims.IsAdmin)
				next(w, r.WithContext(ctx))
				return
			}
		}
		next(w, r)
	}
}

func extractAPIKey(r *http.Request) string {
	return r.Header.Get("X-API-Key")
}

func extractBearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	return ""
}
