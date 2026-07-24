package pixabay

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/peon-union/media-kernel/internal/log"
	"github.com/peon-union/media-kernel/internal/media"
	"github.com/peon-union/media-kernel/internal/model"
	"github.com/peon-union/media-kernel/internal/plugin"
	"github.com/peon-union/media-kernel/internal/ratelimit"
)

const (
	defaultBaseURL = "https://pixabay.com/api/"
	defaultTimeout = 30 * time.Second
	defaultPerPage = 20
	maxPerPage     = 200
)

// pixabayPlugin 实现 plugin.Plugin 接口。
type pixabayPlugin struct {
	apiKey    string
	client    *http.Client
	logger    log.Logger
	rateLimit *ratelimit.Bucket
}

// New 创建 Pixabay 插件实例。
func New() plugin.Plugin {
	return &pixabayPlugin{
		client: &http.Client{Timeout: defaultTimeout},
	}
}

func (p *pixabayPlugin) Init(config map[string]interface{}, logger log.Logger) error {
	p.logger = logger
	p.rateLimit = ratelimit.NewBucket(1, 2) // 每秒1次，突发2次

	if apiKey, ok := config["api_key"].(string); ok && apiKey != "" {
		p.apiKey = apiKey
		p.logger.Info("Pixabay 插件初始化完成")
	} else {
		p.logger.Warn("Pixabay 插件未配置 api_key，搜索时将返回错误")
	}
	return nil
}

func (p *pixabayPlugin) Manifest() plugin.Manifest {
	return plugin.Manifest{
		Name:                "pixabay",
		Version:             "1.0.0",
		Channel:             "pixabay",
		SupportedActions:    []string{"search"},
		SupportedMediaTypes: []string{"image", "video", "audio"},
		Params: []plugin.ParamDef{
			{Name: "image_type", Label: "图片类型", Type: "select", Default: "photo", Options: []string{"photo", "illustration", "vector"}, Description: "筛选图片类型"},
			{Name: "orientation", Label: "方向", Type: "select", Default: "all", Options: []string{"all", "horizontal", "vertical"}, Description: "图片方向"},
			{Name: "safesearch", Label: "安全搜索", Type: "boolean", Default: true, Description: "过滤成人内容"},
			{Name: "category", Label: "分类", Type: "string", Required: false, Description: "按分类筛选（如 nature、animals）"},
		},
	}
}

func (p *pixabayPlugin) Execute(ctx *plugin.ActionContext, req *plugin.ActionRequest) (*plugin.ActionResult, error) {
	switch req.Action {
	case "search":
		return p.search(ctx, req)
	default:
		return nil, fmt.Errorf("pixabay: 不支持的操作 %q", req.Action)
	}
}

func (p *pixabayPlugin) Shutdown() error {
	p.logger.Info("Pixabay 插件已关闭")
	return nil
}

// MediaHandler 实现 plugin.MediaHandlerProvider 接口。
func (p *pixabayPlugin) MediaHandler() interface{} {
	return &pixabayMediaHandler{}
}

// pixabayMediaHandler 处理 Pixabay 媒体资源。
// Save：存 CDN URL 到 SourceRef；Handle：302 重定向到 CDN。
type pixabayMediaHandler struct{}

func (h *pixabayMediaHandler) Save(ctx context.Context, opts *media.SaveOptions) (string, error) {
	if opts.SourceRefHint == "" {
		return "", fmt.Errorf("pixabay: SourceRefHint（CDN URL）不能为空")
	}
	// 返回 CDN URL 作为 SourceRef，Dispatcher 会将其存入 MediaFile
	return opts.SourceRefHint, nil
}

func (h *pixabayMediaHandler) Handle(mf *model.MediaFile, w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, mf.SourceRef, http.StatusFound)
}

func detectType(mime string) string {
	switch {
	case len(mime) >= 5 && mime[:5] == "image":
		return "image"
	case len(mime) >= 5 && mime[:5] == "audio":
		return "audio"
	case len(mime) >= 5 && mime[:5] == "video":
		return "video"
	default:
		return "image"
	}
}

// ---------- 搜索实现 ----------

type pixabayHit struct {
	ID           int    `json:"id"`
	PageURL      string `json:"pageURL"`
	Type         string `json:"type"`
	Tags         string `json:"tags"`
	WebFormatURL string `json:"webformatURL"`
	ImageWidth   int    `json:"imageWidth"`
	ImageHeight  int    `json:"imageHeight"`
	ImageSize    int    `json:"imageSize"`
	User         string `json:"user"`
	UserImageURL string `json:"userImageURL"`

	// 视频字段
	Videos map[string]struct {
		URL    string `json:"url"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
		Size   int    `json:"size"`
	} `json:"videos"`

	// 音频字段（Pixabay audio API 单独端点）
}

type pixabayResponse struct {
	Total     int          `json:"total"`
	TotalHits int          `json:"totalHits"`
	Hits      []pixabayHit `json:"hits"`
}

func (p *pixabayPlugin) search(ctx *plugin.ActionContext, req *plugin.ActionRequest) (*plugin.ActionResult, error) {
	if p.apiKey == "" {
		return nil, fmt.Errorf("pixabay: 未配置 api_key，请在 configs/pixabay.yaml 中设置")
	}

	page := 1
	perPage := defaultPerPage

	if req.Params != nil {
		if v, ok := req.Params["page"]; ok {
			if p, ok := v.(float64); ok {
				page = int(p)
			}
		}
		if v, ok := req.Params["per_page"]; ok {
			if pp, ok := v.(float64); ok {
				perPage = int(pp)
			}
		}
	}

	if perPage < 1 {
		perPage = defaultPerPage
	}
	if perPage > maxPerPage {
		perPage = maxPerPage
	}

	// 构建请求 URL（含自定义参数）
	apiURL := buildSearchURL(p.apiKey, req.MediaType, req.Query, page, perPage, req.Params)
	p.logger.Debug("Pixabay 请求", log.String("url", apiURL))

	// 限流：等待令牌
	p.rateLimit.Wait()

	// 发送请求
	resp, err := p.client.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("pixabay: 请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("pixabay: API 返回 %d: %s", resp.StatusCode, string(body))
	}

	var apiResp pixabayResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("pixabay: 解析响应失败: %w", err)
	}

	// 转换结果
	items := make([]plugin.ResourceItem, 0, len(apiResp.Hits))
	for _, hit := range apiResp.Hits {
		item, err := p.hitToItem(ctx, hit, req.MediaType)
		if err != nil {
			p.logger.Warn("跳过无效结果", log.Int("hit_id", hit.ID), log.ErrorField(err))
			continue
		}
		items = append(items, *item)
	}

	return &plugin.ActionResult{
		Items: items,
		Total: int64(apiResp.TotalHits),
	}, nil
}

func (p *pixabayPlugin) hitToItem(ctx *plugin.ActionContext, hit pixabayHit, mediaType string) (*plugin.ResourceItem, error) {
	// 确定文件 URL 和 MIME
	fileURL, mimeType := resolveFileURL(hit, mediaType)
	if fileURL == "" {
		return nil, fmt.Errorf("无法获取文件 URL")
	}

	// 构造文件名
	filename := extractFilename(fileURL, mediaType)

	// 保存到 Dispatcher（PixabayHandler 会自行处理——存 CDN URL）
	fileRef, err := ctx.Save(&media.SaveOptions{
		Filename:      filename,
		MIMEType:      mimeType,
		Data:          nil,
		SourceRefHint: fileURL,
	})
	if err != nil {
		return nil, fmt.Errorf("保存文件元数据失败: %w", err)
	}

	// 构造标签列表
	tags := strings.Split(hit.Tags, ", ")
	metadata := map[string]any{
		"license":      "Pixabay License (免费可商用)",
		"author":       hit.User,
		"tags":         tags,
		"page_url":     hit.PageURL,
		"external_url": fileURL,
	}
	if hit.ImageWidth > 0 {
		metadata["width"] = hit.ImageWidth
	}
	if hit.ImageHeight > 0 {
		metadata["height"] = hit.ImageHeight
	}

	return &plugin.ResourceItem{
		FileRef: plugin.FileRef{
			ID:   fileRef.ID,
			URI:  fileRef.URI,
			Type: fileRef.Type,
		},
		SourceID: fmt.Sprintf("%d", hit.ID),
		Title:    strings.Join(tags, " · "),
		Metadata: metadata,
	}, nil
}

// buildSearchURL 构建 Pixabay API 请求 URL。
// extraParams 来自前端自定义参数（如 image_type、orientation 等）。
func buildSearchURL(apiKey, mediaType, query string, page, perPage int, extraParams map[string]any) string {
	q := url.Values{}
	q.Set("key", apiKey)
	q.Set("q", query)
	q.Set("page", strconv.Itoa(page))
	q.Set("per_page", strconv.Itoa(perPage))

	var baseURL string
	switch mediaType {
	case "video":
		baseURL = "https://pixabay.com/api/videos/"
		q.Set("video_type", "all")
	case "audio":
		baseURL = defaultBaseURL
		q.Set("image_type", "all")
	default:
		baseURL = defaultBaseURL
		q.Set("image_type", "photo")
		q.Set("safesearch", "true")
	}

	// 注入前端传入的自定义参数
	if extraParams != nil {
		for k, v := range extraParams {
			if k == "channel" || k == "page" || k == "per_page" {
				continue // 跳过系统参数
			}
			switch val := v.(type) {
			case string:
				if val != "" {
					q.Set(k, val)
				}
			case bool:
				q.Set(k, strconv.FormatBool(val))
			case float64:
				q.Set(k, strconv.FormatFloat(val, 'f', -1, 64))
			}
		}
	}

	return baseURL + "?" + q.Encode()
}

// resolveFileURL 从 hit 中提取最佳文件 URL 和 MIME 类型。
func resolveFileURL(hit pixabayHit, mediaType string) (string, string) {
	switch mediaType {
	case "video":
		// 取第一个可用视频格式
		for _, quality := range []string{"large", "medium", "small", "tiny"} {
			if v, ok := hit.Videos[quality]; ok && v.URL != "" {
				return v.URL, "video/mp4"
			}
		}
		return "", ""

	case "audio":
		// Pixabay 音频搜索结果在标准 API 中较少，使用 webformatURL 作为回退
		if hit.WebFormatURL != "" {
			return hit.WebFormatURL, "audio/mpeg"
		}
		return "", ""

	default: // image
		if hit.WebFormatURL != "" {
			return hit.WebFormatURL, "image/jpeg"
		}
		// 回退到 PageURL
		if hit.PageURL != "" {
			return hit.PageURL, "image/jpeg"
		}
		return "", ""
	}
}

// extractFilename 从 URL 中提取文件名。
func extractFilename(fileURL, mediaType string) string {
	// 从 URL 最后一部分提取
	if idx := strings.LastIndex(fileURL, "/"); idx >= 0 {
		raw := fileURL[idx+1:]
		// 移除 URL 查询参数
		if qIdx := strings.Index(raw, "?"); qIdx >= 0 {
			raw = raw[:qIdx]
		}
		if raw != "" {
			return raw
		}
	}
	// 后备：使用时间戳
	return fmt.Sprintf("%s_%d.%s", mediaType, time.Now().Unix(), mimeExt(mediaType))
}

func mimeExt(mediaType string) string {
	switch mediaType {
	case "video":
		return "mp4"
	case "audio":
		return "mp3"
	default:
		return "jpg"
	}
}

// 确保 io.ReadAll 被使用
var _ = io.ReadAll
