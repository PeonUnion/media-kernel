package plugin

import (
	"context"

	"github.com/peon-union/media-kernel/internal/log"
	"github.com/peon-union/media-kernel/internal/media"
)

// Config 插件配置接口。
type Config interface {
	GetString(key string) string
	GetInt(key string) int
	GetBool(key string) bool
}

// ActionContext 插件执行操作时的上下文。
type ActionContext struct {
	Context      context.Context
	Logger       log.Logger
	Dispatcher   *media.Dispatcher
	Channel      string // 当前插件的 channel（来自 Manifest）
	PluginConfig Config
}

// Save 快捷方法：按当前插件 channel 保存文件。
func (ctx *ActionContext) Save(opts *media.SaveOptions) (*media.FileRef, error) {
	return ctx.Dispatcher.Save(ctx.Context, ctx.Channel, opts)
}

// ParamDef 自定义参数定义，前端据此渲染输入控件。
type ParamDef struct {
	Name        string      `json:"name"`     // 参数名，作为 Params map 的 key
	Label       string      `json:"label"`    // 前端显示标签
	Type        string      `json:"type"`     // string / number / boolean / select
	Required    bool        `json:"required"` // 是否必填
	Default     interface{} `json:"default,omitempty"`
	Options     []string    `json:"options,omitempty"`     // select 类型时的选项
	Description string      `json:"description,omitempty"` // 帮助文字
}

// Manifest 插件元数据。
type Manifest struct {
	Name                string     `json:"name"`
	Version             string     `json:"version"`
	Channel             string     `json:"channel"`
	SupportedActions    []string   `json:"supported_actions"`
	SupportedMediaTypes []string   `json:"supported_media_types"`
	Params              []ParamDef `json:"params,omitempty"` // 自定义参数
}

// Plugin 是系统插件必须实现的接口。
type Plugin interface {
	// Init 初始化插件（在加载时调用）。
	Init(config map[string]interface{}, logger log.Logger) error
	// Manifest 返回插件元数据。
	Manifest() Manifest
	// Execute 执行插件操作（搜索或生成）。
	Execute(ctx *ActionContext, req *ActionRequest) (*ActionResult, error)
	// Shutdown 释放资源（可选实现）。
	Shutdown() error
}

// MediaHandlerProvider 可选接口：插件若实现了此接口，
// 内核会在初始化时自动将其 MediaHandler 注册到媒体分发器。
type MediaHandlerProvider interface {
	// MediaHandler 返回该插件对应的媒体资源处理器。
	// 当 /media/{type}/{id} 请求的 PluginChannel 匹配时由分发器调用。
	MediaHandler() interface{}
}
