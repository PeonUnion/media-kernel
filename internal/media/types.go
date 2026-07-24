package media

import (
	"context"
	"io"
	"net/http"

	"github.com/peon-union/media-kernel/internal/model"
)

// SaveOptions 保存选项。handler 自行解释各字段含义。
type SaveOptions struct {
	Filename      string
	MIMEType      string
	Data          io.Reader
	SourceRefHint string // handler 自行决定存什么（URL / 路径 / JSON / ID）
	Metadata      map[string]string
}

// FileRef 文件引用。
type FileRef struct {
	ID   string `json:"id"`
	URI  string `json:"uri"`
	Type string `json:"type"`
}

// MediaHandler 插件注册的媒体资源全权处理器。
type MediaHandler interface {
	// Save 处理保存逻辑，返回要存入 MediaFile.SourceRef 的字符串。
	// Dispatcher 负责生成 UUID 并创建 MediaFile 记录。
	// opts.SourceRefHint — 插件传入的引用（CDN URL / 自定义数据）
	// 返回值 sourceRef — 存入 MediaFile.SourceRef 的不透明数据
	Save(ctx context.Context, opts *SaveOptions) (sourceRef string, err error)

	// Handle 处理 HTTP 请求。w/r 全权交给 handler。
	Handle(mf *model.MediaFile, w http.ResponseWriter, r *http.Request)
}
