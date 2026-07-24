package unsplash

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
	searchURL      = "https://api.unsplash.com/search/photos"
	defaultTimeout = 30 * time.Second
	defaultPerPage = 20
	maxPerPage     = 30
)

// unsplashPlugin 实现 plugin.Plugin 接口。
type unsplashPlugin struct {
	apiKey    string
	client    *http.Client
	logger    log.Logger
	rateLimit *ratelimit.Bucket
}

// New 创建 Unsplash 插件实例。
func New() plugin.Plugin {
	return &unsplashPlugin{
		client: &http.Client{Timeout: defaultTimeout},
	}
}

func (p *unsplashPlugin) Init(config map[string]interface{}, logger log.Logger) error {
	p.logger = logger
	// Unsplash OAuth2 免费层 5000 次/小时 ≈ 1.4 req/s，保守设为 1 req/s burst 3
	p.rateLimit = ratelimit.NewBucket(1, 3)

	if apiKey, ok := config["api_key"].(string); ok && apiKey != "" {
		p.apiKey = apiKey
		p.logger.Info("Unsplash 插件初始化完成")
	} else {
		p.logger.Warn("Unsplash 插件未配置 api_key，搜索时将返回错误")
	}
	return nil
}

func (p *unsplashPlugin) Manifest() plugin.Manifest {
	return plugin.Manifest{
		Name:                "unsplash",
		Version:             "1.0.0",
		Channel:             "unsplash",
		SupportedActions:    []string{"search"},
		SupportedMediaTypes: []string{"image"},
		Params: []plugin.ParamDef{
			{Name: "orientation", Label: "方向", Type: "select", Default: "", Options: []string{"", "landscape", "portrait", "squarish"}, Description: "筛选方向"},
			{Name: "color", Label: "色调", Type: "select", Default: "", Options: []string{"", "black_and_white", "black", "white", "yellow", "orange", "red", "purple", "magenta", "green", "teal", "blue"}, Description: "按主色调筛选"},
			{Name: "order_by", Label: "排序", Type: "select", Default: "relevant", Options: []string{"relevant", "latest"}, Description: "搜索结果排序"},
			{Name: "content_filter", Label: "内容过滤", Type: "select", Default: "low", Options: []string{"low", "high"}, Description: "安全搜索级别"},
		},
	}
}

func (p *unsplashPlugin) Execute(ctx *plugin.ActionContext, req *plugin.ActionRequest) (*plugin.ActionResult, error) {
	switch req.Action {
	case "search":
		return p.search(ctx, req)
	default:
		return nil, fmt.Errorf("unsplash: 不支持的操作 %q", req.Action)
	}
}

func (p *unsplashPlugin) Shutdown() error {
	p.logger.Info("Unsplash 插件已关闭")
	return nil
}

// MediaHandler 实现 plugin.MediaHandlerProvider 接口。
func (p *unsplashPlugin) MediaHandler() interface{} {
	return &unsplashMediaHandler{}
}

type unsplashMediaHandler struct{}

func (h *unsplashMediaHandler) Save(ctx context.Context, opts *media.SaveOptions) (string, error) {
	if opts.SourceRefHint == "" {
		return "", fmt.Errorf("unsplash: SourceRefHint（CDN URL）不能为空")
	}
	return opts.SourceRefHint, nil
}

func (h *unsplashMediaHandler) Handle(mf *model.MediaFile, w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, mf.SourceRef, http.StatusFound)
}

// ---------- API 数据模型 ----------

type unsplashUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
}

type unsplashURLs struct {
	Raw     string `json:"raw"`
	Full    string `json:"full"`
	Regular string `json:"regular"`
	Small   string `json:"small"`
	Thumb   string `json:"thumb"`
}

type unsplashLinks struct {
	Download         string `json:"download"`
	DownloadLocation string `json:"download_location"`
	HTML             string `json:"html"`
}

type unsplashTag struct {
	Title string `json:"title"`
}

type unsplashResult struct {
	ID             string        `json:"id"`
	Width          int           `json:"width"`
	Height         int           `json:"height"`
	Color          string        `json:"color"`
	Description    string        `json:"description"`
	AltDescription string        `json:"alt_description"`
	URLs           unsplashURLs  `json:"urls"`
	Links          unsplashLinks `json:"links"`
	User           unsplashUser  `json:"user"`
	Tags           []unsplashTag `json:"tags"`
	Likes          int           `json:"likes"`
}

type unsplashSearchResponse struct {
	Total      int              `json:"total"`
	TotalPages int              `json:"total_pages"`
	Results    []unsplashResult `json:"results"`
}

// ---------- 搜索实现 ----------

func (p *unsplashPlugin) search(ctx *plugin.ActionContext, req *plugin.ActionRequest) (*plugin.ActionResult, error) {
	if p.apiKey == "" {
		return nil, fmt.Errorf("unsplash: 未配置 api_key，请在 configs/unsplash.yaml 中设置")
	}

	page := 1
	perPage := defaultPerPage
	if req.Params != nil {
		if v, ok := req.Params["page"].(float64); ok {
			page = int(v)
		}
		if v, ok := req.Params["per_page"].(float64); ok {
			perPage = int(v)
		}
	}
	if perPage < 1 {
		perPage = defaultPerPage
	}
	if perPage > maxPerPage {
		perPage = maxPerPage
	}

	apiURL := buildUnsplashURL(req.Query, page, perPage, req.Params)
	p.logger.Debug("Unsplash 请求", log.String("url", apiURL))

	p.rateLimit.Wait()

	resp, err := p.doRequest(apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unsplash: API 返回 %d: %s", resp.StatusCode, string(body))
	}

	var apiResp unsplashSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("unsplash: 解析响应失败: %w", err)
	}

	items := make([]plugin.ResourceItem, 0, len(apiResp.Results))
	for _, r := range apiResp.Results {
		item, err := p.resultToItem(ctx, r)
		if err != nil {
			p.logger.Warn("跳过无效结果", log.String("photo_id", r.ID), log.ErrorField(err))
			continue
		}
		items = append(items, *item)

		// 异步触发下载追踪（不阻塞响应）
		go p.trackDownload(r.Links.DownloadLocation)
	}

	return &plugin.ActionResult{
		Items: items,
		Total: int64(apiResp.Total),
	}, nil
}

func (p *unsplashPlugin) doRequest(apiURL string) (*http.Response, error) {
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("unsplash: 创建请求失败: %w", err)
	}
	req.Header.Set("Authorization", "Client-ID "+p.apiKey)
	return p.client.Do(req)
}

func (p *unsplashPlugin) resultToItem(ctx *plugin.ActionContext, r unsplashResult) (*plugin.ResourceItem, error) {
	// 使用 Regular 尺寸作为展示链接
	fileURL := r.URLs.Regular
	if fileURL == "" {
		fileURL = r.URLs.Small
	}
	if fileURL == "" {
		return nil, fmt.Errorf("无可用的图片 URL")
	}

	mimeType := "image/jpeg"
	filename := fmt.Sprintf("unsplash-%s.jpg", r.ID)

	fileRef, err := ctx.Save(&media.SaveOptions{
		Filename:      filename,
		MIMEType:      mimeType,
		Data:          nil,
		SourceRefHint: fileURL,
	})
	if err != nil {
		return nil, fmt.Errorf("保存文件元数据失败: %w", err)
	}

	title := r.AltDescription
	if title == "" {
		title = r.Description
	}
	if title == "" {
		title = fmt.Sprintf("Unsplash Photo by %s", r.User.Name)
	}

	// 收集 tags
	tags := make([]string, 0, len(r.Tags))
	for _, t := range r.Tags {
		tags = append(tags, t.Title)
	}

	return &plugin.ResourceItem{
		FileRef: plugin.FileRef{
			ID:   fileRef.ID,
			URI:  fileRef.URI,
			Type: "image",
		},
		SourceID: r.ID,
		Title:    title,
		Metadata: map[string]any{
			"license":         "Unsplash License (免费可商用，无需署名)",
			"author":          r.User.Name,
			"author_username": r.User.Username,
			"width":           r.Width,
			"height":          r.Height,
			"color":           r.Color,
			"tags":            tags,
			"likes":           r.Likes,
			"external_url":    r.Links.HTML,
			"image_url":       fileURL,
		},
	}, nil
}

// trackDownload 触发 Unsplash 下载追踪（API 要求）。
func (p *unsplashPlugin) trackDownload(downloadURL string) {
	if downloadURL == "" || p.apiKey == "" {
		return
	}
	req, err := http.NewRequest("GET", downloadURL, nil)
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Client-ID "+p.apiKey)
	resp, err := p.client.Do(req)
	if err == nil {
		resp.Body.Close()
	}
}

// ---------- URL 构建 ----------

func buildUnsplashURL(query string, page, perPage int, params map[string]any) string {
	q := url.Values{}
	q.Set("query", query)
	q.Set("page", strconv.Itoa(page))
	q.Set("per_page", strconv.Itoa(perPage))

	if params != nil {
		for _, key := range []string{"orientation", "color", "order_by", "content_filter"} {
			if v, ok := params[key].(string); ok && v != "" {
				q.Set(key, v)
			}
		}
	}

	return searchURL + "?" + q.Encode()
}

// ---------- 工具函数 ----------

var _ = strings.TrimSpace // 保留 import
