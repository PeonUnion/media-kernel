package mcp

import (
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/peon-union/media-kernel/internal/auth"
	"github.com/peon-union/media-kernel/internal/config"
	"github.com/peon-union/media-kernel/internal/log"
	"github.com/peon-union/media-kernel/internal/plugin"
)

// Server MCP 服务包装器，提供与 AI 助手交互的标准协议接口。
type Server struct {
	mcpServer   *server.MCPServer
	pluginMgr   *plugin.Manager
	authManager *auth.Manager
	cfg         *config.MCPConfig
	logger      log.Logger
}

// NewServer 创建 MCP 服务器。
func NewServer(
	pluginMgr *plugin.Manager,
	authManager *auth.Manager,
	cfg *config.MCPConfig,
	logger log.Logger,
) *Server {
	s := &Server{
		mcpServer: server.NewMCPServer(
			"media-kernel-mcp",
			"2.0.0",
			server.WithLogging(),
			server.WithToolCapabilities(true),
		),
		pluginMgr:   pluginMgr,
		authManager: authManager,
		cfg:         cfg,
		logger:      logger.With(log.String("component", "mcp")),
	}

	// 注册 MCP 工具
	s.registerTools()

	return s
}

// registerTools 向 MCP Client 宣告工具。
// 使用 v0.5.0 API: NewTool(name, description, inputSchema map[string]interface{})
func (s *Server) registerTools() {
	// media_search 工具
	searchTool := mcp.NewTool("media_search",
		"根据描述查询免费多媒体资源（图片/音频/视频）",
		map[string]interface{}{
			"channel": map[string]interface{}{
				"type":        "string",
				"description": "插件渠道名称",
			},
			"media_type": map[string]interface{}{
				"type":        "string",
				"description": "媒体类型",
				"enum":        []string{"image", "audio", "video"},
			},
			"query": map[string]interface{}{
				"type":        "string",
				"description": "搜索关键词",
			},
			"page": map[string]interface{}{
				"type":        "integer",
				"description": "分页页码",
			},
			"per_page": map[string]interface{}{
				"type":        "integer",
				"description": "每页数量",
			},
		},
	)

	// media_generate 工具
	generateTool := mcp.NewTool("media_generate",
		"使用 AI 生成指定的多媒体内容",
		map[string]interface{}{
			"channel": map[string]interface{}{
				"type":        "string",
				"description": "插件渠道名称",
			},
			"media_type": map[string]interface{}{
				"type":        "string",
				"description": "媒体类型",
			},
			"prompt": map[string]interface{}{
				"type":        "string",
				"description": "生成提示词",
			},
			"size": map[string]interface{}{
				"type":        "string",
				"description": "生成尺寸（如图片: 1024x1024）",
			},
			"duration": map[string]interface{}{
				"type":        "integer",
				"description": "生成时长（音频/视频，单位秒）",
			},
			"voice": map[string]interface{}{
				"type":        "string",
				"description": "语音类型（音频生成）",
			},
		},
	)

	// v0.5.0 的 handler 签名: func(arguments map[string]interface{}) (*mcp.CallToolResult, error)
	s.mcpServer.AddTool(searchTool, s.handleMediaSearch)
	s.mcpServer.AddTool(generateTool, s.handleMediaGenerate)

	s.logger.Info("MCP 工具已注册", log.String("tools", "media_search, media_generate"))
}

// handleMediaSearch 处理 MCP media_search 工具调用。
func (s *Server) handleMediaSearch(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
	channel, _ := arguments["channel"].(string)
	mediaType, _ := arguments["media_type"].(string)
	query, _ := arguments["query"].(string)

	if channel == "" || mediaType == "" || query == "" {
		return NewToolResultError("缺少必要参数: channel, media_type, query"), nil
	}

	page := 1
	perPage := 20
	if p, ok := arguments["page"].(float64); ok {
		page = int(p)
	}
	if pp, ok := arguments["per_page"].(float64); ok {
		perPage = int(pp)
	}

	actionReq := &plugin.ActionRequest{
		Action:    "search",
		MediaType: mediaType,
		Query:     query,
		Params: map[string]any{
			"channel":  channel,
			"page":     page,
			"per_page": perPage,
		},
	}

	result, err := s.pluginMgr.Execute(channel, actionReq)
	if err != nil {
		s.logger.Error("MCP 搜索失败", log.String("channel", channel), log.ErrorField(err))
		return NewToolResultError(fmt.Sprintf("搜索失败: %v", err)), nil
	}

	return s.formatSearchResult(result), nil
}

// handleMediaGenerate 处理 MCP media_generate 工具调用。
func (s *Server) handleMediaGenerate(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
	channel, _ := arguments["channel"].(string)
	mediaType, _ := arguments["media_type"].(string)
	prompt, _ := arguments["prompt"].(string)
	if prompt == "" {
		prompt, _ = arguments["query"].(string)
	}

	if channel == "" || mediaType == "" || prompt == "" {
		return NewToolResultError("缺少必要参数: channel, media_type, prompt/query"), nil
	}

	// 构建 Params
	params := make(map[string]any)
	for k, v := range arguments {
		if k != "channel" && k != "media_type" && k != "prompt" && k != "query" {
			params[k] = v
		}
	}
	params["channel"] = channel

	actionReq := &plugin.ActionRequest{
		Action:    "generate",
		MediaType: mediaType,
		Query:     prompt,
		Params:    params,
	}

	result, err := s.pluginMgr.Execute(channel, actionReq)
	if err != nil {
		s.logger.Error("MCP 生成失败", log.String("channel", channel), log.ErrorField(err))
		return NewToolResultError(fmt.Sprintf("生成失败: %v", err)), nil
	}

	return s.formatGenerateResult(result), nil
}

// formatSearchResult 格式化搜索结果，便于 AI 模型阅读。
func (s *Server) formatSearchResult(result *plugin.ActionResult) *mcp.CallToolResult {
	if len(result.Items) == 0 {
		return NewToolResultText("未找到匹配的资源。")
	}

	text := fmt.Sprintf("找到 %d 个资源（共 %d 个）:\n\n", len(result.Items), result.Total)
	for i, item := range result.Items {
		uri := fmt.Sprintf("/media/%s/%s", item.FileRef.Type, item.FileRef.ID)
		text += fmt.Sprintf("[%d] 标题: %s\n", i+1, item.Title)
		text += fmt.Sprintf("    资源 URI: %s\n", uri)
		text += fmt.Sprintf("    来源 ID: %s\n", item.SourceID)
		if item.Metadata != nil {
			if license, ok := item.Metadata["license"]; ok {
				text += fmt.Sprintf("    许可证: %v\n", license)
			}
		}
		text += "\n"
	}

	return NewToolResultText(text)
}

// formatGenerateResult 格式化生成结果。
func (s *Server) formatGenerateResult(result *plugin.ActionResult) *mcp.CallToolResult {
	if len(result.Items) == 0 {
		return NewToolResultText("生成完成，但未返回具体资源。")
	}

	text := "已成功生成以下多媒体内容:\n\n"
	for i, item := range result.Items {
		uri := fmt.Sprintf("/media/%s/%s", item.FileRef.Type, item.FileRef.ID)
		text += fmt.Sprintf("[%d] 标题: %s\n", i+1, item.Title)
		text += fmt.Sprintf("    资源 URI: %s\n", uri)
		text += "\n"
	}

	return NewToolResultText(text)
}

// GetMCPServer 返回底层的 mcp-go Server 实例。
func (s *Server) GetMCPServer() *server.MCPServer {
	return s.mcpServer
}

// ServeStdio 启动 Stdio 模式 MCP 服务器（阻塞当前协程）。
func (s *Server) ServeStdio() error {
	s.logger.Info("MCP Stdio 服务器启动，等待标准输入...")
	return server.ServeStdio(s.mcpServer)
}

// StartSSEWithAddr 在指定地址上启动独立的 SSE HTTP 服务器。
// 由于 mcp-go v0.5.0 的 SSEServer 内部路由（/sse, /message）是固定的，
// 推荐使用独立地址启动 SSE 服务器，而非嵌入现有 HTTP mux。
func (s *Server) StartSSEWithAddr(addr string) error {
	s.logger.Info("MCP SSE 服务器启动", log.String("address", addr))
	sseServer := server.NewSSEServer(s.mcpServer, "http://"+addr)
	return sseServer.Start(addr)
}
