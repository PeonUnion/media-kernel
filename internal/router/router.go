package router

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/peon-union/media-kernel/internal/auth"
	"github.com/peon-union/media-kernel/internal/log"
	"github.com/peon-union/media-kernel/internal/media"
	"github.com/peon-union/media-kernel/internal/plugin"
	"github.com/peon-union/media-kernel/internal/web"
)

// Router HTTP 路由管理器。
type Router struct {
	mux            *http.ServeMux
	pluginMgr      *plugin.Manager
	authMiddleware *auth.Middleware
	authManager    *auth.Manager
	mediaHandler   *media.Dispatcher
	jwtSecret      string
	version        string
	commit         string
	logger         log.Logger
	webHandler     http.Handler
}

// NewRouter 创建 HTTP 路由管理器。
func NewRouter(
	pluginMgr *plugin.Manager,
	authMiddleware *auth.Middleware,
	authManager *auth.Manager,
	mediaHandler *media.Dispatcher,
	jwtSecret string,
	version string,
	commit string,
	logger log.Logger,
) *Router {
	r := &Router{
		mux:            http.NewServeMux(),
		pluginMgr:      pluginMgr,
		authMiddleware: authMiddleware,
		authManager:    authManager,
		mediaHandler:   mediaHandler,
		jwtSecret:      jwtSecret,
		version:        version,
		commit:         commit,
		logger:         logger,
	}
	r.initWebHandler()
	return r
}

// initWebHandler 初始化 Web 静态文件处理器。
// 优先从嵌入的 dist 读取，若不存在则退回到开发模式磁盘目录。
func (r *Router) initWebHandler() {
	// 尝试嵌入的 dist
	distFS, err := web.DistFS()
	if err == nil {
		r.webHandler = r.spaHandler(distFS)
		r.logger.Info("Web 界面已加载（嵌入模式）")
		return
	}

	// 开发模式：从磁盘目录读取
	if distDir := web.DistDir(); distDir != "" {
		r.webHandler = r.spaHandler(os.DirFS(distDir))
		r.logger.Info("Web 界面已加载（开发模式）", log.String("dir", distDir))
		return
	}

	// 无前端资源
	r.webHandler = http.NotFoundHandler()
	r.logger.Warn("Web 界面未找到，请在 web/ 目录执行 pnpm build")
}

// spaHandler 创建 SPA 处理器：先尝试静态文件，未找到则返回 index.html。
func (r *Router) spaHandler(content fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(content))
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		// 仅处理非 API 路径
		path := req.URL.Path
		if strings.HasPrefix(path, "/api/") || strings.HasPrefix(path, "/media/") {
			http.NotFound(w, req)
			return
		}

		// 尝试返回静态文件
		if path != "/" {
			// 检查文件是否存在
			f, err := content.Open(strings.TrimPrefix(path, "/"))
			if err == nil {
				f.Close()
				fileServer.ServeHTTP(w, req)
				return
			}
		}

		// SPA fallback: 返回 index.html
		indexContent, err := fs.ReadFile(content, "index.html")
		if err != nil {
			http.Error(w, "Frontend not built", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write(indexContent)
	})
}

// SetupRoutes 注册所有 API 路由。
func (r *Router) SetupRoutes() {
	// 健康检查
	r.mux.HandleFunc("GET /api/v1/health", r.handleHealth)

	// 统一资源访问路由 /media/{type}/{id}
	r.mux.Handle("GET /media/", r.mediaHandler)

	// 登录（无需认证）
	r.mux.HandleFunc("POST /api/v1/auth/login", r.handleLogin)

	// 修改密码（需要认证）
	r.mux.HandleFunc("PUT /api/v1/auth/password", r.authMiddleware.AuthenticateAPIKey(r.handleChangePassword))

	// 获取可用渠道列表
	r.mux.HandleFunc("GET /api/v1/channels", r.handleChannels)

	// Web 界面（SPA）
	r.mux.Handle("/", r.webHandler)

	// 媒体搜索（需要认证）
	r.mux.HandleFunc("GET /api/v1/media/search", r.authMiddleware.AuthenticateAPIKey(r.handleMediaSearch))

	// 媒体生成（需要认证）
	r.mux.HandleFunc("POST /api/v1/media/generate", r.authMiddleware.AuthenticateAPIKey(r.handleMediaGenerate))

	// API Key 管理（需要认证，仅管理员）
	r.mux.HandleFunc("POST /api/v1/apikeys", r.authMiddleware.AuthenticateAPIKey(r.handleCreateAPIKey))
	r.mux.HandleFunc("GET /api/v1/apikeys", r.authMiddleware.AuthenticateAPIKey(r.handleListAPIKeys))

	r.logger.Info("HTTP 路由已注册")
}

// ServeHTTP 实现 http.Handler 接口。
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")

	start := time.Now()
	r.logger.Info("HTTP 请求",
		log.String("method", req.Method),
		log.String("path", req.URL.Path),
	)

	lrw := &loggingResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}
	r.mux.ServeHTTP(lrw, req)

	r.logger.Debug("HTTP 响应",
		log.String("method", req.Method),
		log.String("path", req.URL.Path),
		log.Int("status", lrw.statusCode),
		log.String("elapsed", time.Since(start).String()),
	)
}

type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

// handleHealth 健康检查端点。
func (r *Router) handleHealth(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "ok",
		"version": r.version,
		"commit":  r.commit,
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

// handleLogin 处理用户密码登录，返回 JWT token。
func (r *Router) handleLogin(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if body.Username == "" || body.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "用户名和密码不能为空"})
		return
	}

	user, err := r.authManager.Authenticate(body.Username, body.Password)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "用户名或密码错误"})
		return
	}

	// 签发 JWT token
	token, err := auth.IssueToken(user.ID, user.Username, user.IsAdmin, r.jwtSecret)
	if err != nil {
		r.logger.Error("签发 token 失败", log.ErrorField(err))
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "登录失败"})
		return
	}

	r.logger.Info("用户登录成功", log.String("username", body.Username))
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"token":    token,
		"username": user.Username,
		"is_admin": user.IsAdmin,
	})
}

// handleChangePassword 修改当前用户密码。
func (r *Router) handleChangePassword(w http.ResponseWriter, req *http.Request) {
	userID, ok := req.Context().Value(auth.ContextKeyUserID).(uint)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未认证"})
		return
	}

	var body struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if body.OldPassword == "" || body.NewPassword == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "旧密码和新密码不能为空"})
		return
	}
	if body.NewPassword == body.OldPassword {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "新密码不能与旧密码相同"})
		return
	}
	if len(body.NewPassword) < 8 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "新密码长度不能少于8位"})
		return
	}

	if err := r.authManager.ChangePassword(userID, body.OldPassword, body.NewPassword); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	r.logger.Info("密码已修改", log.Uint("user_id", userID))
	writeJSON(w, http.StatusOK, map[string]interface{}{"message": "密码修改成功"})
}

// handleChannels 返回可用渠道列表（含参数定义）。
func (r *Router) handleChannels(w http.ResponseWriter, req *http.Request) {
	names := r.pluginMgr.ListPlugins()
	type chInfo struct {
		Name       string            `json:"name"`
		Label      string            `json:"label"`
		Actions    []string          `json:"actions"`
		MediaTypes []string          `json:"media_types"`
		Params     []plugin.ParamDef `json:"params,omitempty"`
	}
	channels := make([]chInfo, 0, len(names))
	for _, name := range names {
		ch := chInfo{Name: name, Label: name}
		// 通过插件管理器获取 Manifest 信息
		if manifest := r.pluginMgr.GetManifest(name); manifest != nil {
			ch.Label = manifest.Channel
			ch.Actions = manifest.SupportedActions
			ch.MediaTypes = manifest.SupportedMediaTypes
			ch.Params = manifest.Params
		}
		channels = append(channels, ch)
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"channels": channels,
	})
}

// handleMediaSearch 媒体搜索处理。
func (r *Router) handleMediaSearch(w http.ResponseWriter, req *http.Request) {
	channel := req.URL.Query().Get("channel")
	mediaType := req.URL.Query().Get("media_type")
	query := req.URL.Query().Get("query")

	if channel == "" || mediaType == "" || query == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "缺少必要参数: channel, media_type, query"})
		return
	}

	page := parseInt(req.URL.Query().Get("page"), 1)
	perPage := parseInt(req.URL.Query().Get("per_page"), 20)

	actionReq := &plugin.ActionRequest{
		Action:    "search",
		MediaType: mediaType,
		Query:     query,
		Params: map[string]any{
			"page":     page,
			"per_page": perPage,
			"channel":  channel,
		},
	}

	result, err := r.pluginMgr.Execute(channel, actionReq)
	if err != nil {
		r.logger.Error("搜索失败", log.String("channel", channel), log.ErrorField(err))
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// handleMediaGenerate 媒体生成处理。
func (r *Router) handleMediaGenerate(w http.ResponseWriter, req *http.Request) {
	var body map[string]any
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求体解析失败: " + err.Error()})
		return
	}

	channel, _ := body["channel"].(string)
	mediaType, _ := body["media_type"].(string)
	prompt, _ := body["query"].(string)
	if prompt == "" {
		prompt, _ = body["prompt"].(string)
	}

	if channel == "" || mediaType == "" || prompt == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "缺少必要参数: channel, media_type, query/prompt"})
		return
	}

	params := make(map[string]any)
	for k, v := range body {
		if k != "channel" && k != "media_type" && k != "query" && k != "prompt" {
			params[k] = v
		}
	}

	actionReq := &plugin.ActionRequest{
		Action:    "generate",
		MediaType: mediaType,
		Query:     prompt,
		Params:    params,
	}

	result, err := r.pluginMgr.Execute(channel, actionReq)
	if err != nil {
		r.logger.Error("生成失败", log.String("channel", channel), log.ErrorField(err))
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// handleCreateAPIKey 创建新的 API Key（需管理员权限）。
func (r *Router) handleCreateAPIKey(w http.ResponseWriter, req *http.Request) {
	userID, ok := req.Context().Value(auth.ContextKeyUserID).(uint)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未认证"})
		return
	}

	// 检查管理员权限
	isAdmin, _ := req.Context().Value(auth.ContextKeyIsAdmin).(bool)
	if !isAdmin {
		// API Key 认证时 is_admin 可能未设置，需要查库
		user, err := r.authManager.GetUser(userID)
		if err != nil || !user.IsAdmin {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "仅管理员可创建 API Key"})
			return
		}
	}

	var body struct {
		Description string `json:"description"`
	}
	json.NewDecoder(req.Body).Decode(&body)

	apiKey, err := r.authManager.GenerateAPIKey(userID, body.Description)
	if err != nil {
		r.logger.Error("生成 API Key 失败", log.ErrorField(err))
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "生成 API Key 失败"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"api_key":     apiKey,
		"description": body.Description,
	})
}

// handleListAPIKeys 列出当前用户的 API Key。
func (r *Router) handleListAPIKeys(w http.ResponseWriter, req *http.Request) {
	userID, ok := req.Context().Value(auth.ContextKeyUserID).(uint)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未认证"})
		return
	}

	keys, err := r.authManager.ListAPIKeys(userID)
	if err != nil {
		r.logger.Error("查询 API Key 列表失败", log.ErrorField(err))
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "查询失败"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"api_keys": keys,
	})
}

func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func parseInt(s string, defaultVal int) int {
	if s == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(s)
	if err != nil || v <= 0 {
		return defaultVal
	}
	return v
}
