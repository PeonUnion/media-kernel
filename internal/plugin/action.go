package plugin

// ActionRequest 请求结构（系统透传，不解析 Params）。
type ActionRequest struct {
	Action    string         `json:"action"`           // "search" 或 "generate"
	MediaType string         `json:"media_type"`       // "image" | "audio" | "video"
	Query     string         `json:"query"`            // 搜索词或生成 Prompt
	Params    map[string]any `json:"params,omitempty"` // 灵活参数（Page, Size, Duration, Voice, Model 等）
}

// ActionResult 响应结构。
type ActionResult struct {
	Items         []ResourceItem `json:"items,omitempty"`
	Total         int64          `json:"total,omitempty"`
	NextPageToken string         `json:"next_page_token,omitempty"`
}

// ResourceItem 资源条目。
type ResourceItem struct {
	FileRef      FileRef        `json:"file_ref"`
	SourceID     string         `json:"source_id,omitempty"`
	Title        string         `json:"title,omitempty"`
	ThumbnailRef *FileRef       `json:"thumbnail_ref,omitempty"`
	Metadata     map[string]any `json:"metadata,omitempty"`
}

// FileRef 文件引用（插件层定义，与 storage.FileRef 对应）。
type FileRef struct {
	ID   string `json:"id"`   // 系统唯一标识（UUID）
	URI  string `json:"uri"`  // 系统内访问 URI，如 "media://{id}"
	Type string `json:"type"` // 媒体类型 "image"/"audio"/"video"
}
