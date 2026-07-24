package pexels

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
	searchImageURL = "https://api.pexels.com/v1/search"
	searchVideoURL = "https://api.pexels.com/videos/search"
	defaultTimeout = 30 * time.Second
	defaultPerPage = 15
	maxPerPage     = 80
)

// pexelsPlugin 实现 plugin.Plugin 接口。
type pexelsPlugin struct {
	apiKey    string
	client    *http.Client
	logger    log.Logger
	rateLimit *ratelimit.Bucket
}

// New 创建 Pexels 插件实例。
func New() plugin.Plugin {
	return &pexelsPlugin{
		client: &http.Client{Timeout: defaultTimeout},
	}
}

func (p *pexelsPlugin) Init(config map[string]interface{}, logger log.Logger) error {
	p.logger = logger
	// Pexels 免费层 200 次/小时 ≈ 1 req/18s，设为 1 req/20s burst 1
	p.rateLimit = ratelimit.NewBucket(1, 1)

	if apiKey, ok := config["api_key"].(string); ok && apiKey != "" {
		p.apiKey = apiKey
		p.logger.Info("Pexels 插件初始化完成")
	} else {
		p.logger.Warn("Pexels 插件未配置 api_key，搜索时将返回错误")
	}
	return nil
}

func (p *pexelsPlugin) Manifest() plugin.Manifest {
	return plugin.Manifest{
		Name:                "pexels",
		Version:             "1.0.0",
		Channel:             "pexels",
		SupportedActions:    []string{"search"},
		SupportedMediaTypes: []string{"image", "video"},
		Params: []plugin.ParamDef{
			{Name: "orientation", Label: "方向", Type: "select", Default: "", Options: []string{"", "landscape", "portrait", "square"}, Description: "筛选方向"},
			{Name: "size", Label: "尺寸", Type: "select", Default: "", Options: []string{"", "large", "medium", "small"}, Description: "筛选最小尺寸"},
			{Name: "color", Label: "主色调", Type: "string", Required: false, Description: "按十六进制色值或颜色名筛选（如 #FF0000、red、blue）"},
		},
	}
}

func (p *pexelsPlugin) Execute(ctx *plugin.ActionContext, req *plugin.ActionRequest) (*plugin.ActionResult, error) {
	switch req.Action {
	case "search":
		return p.search(ctx, req)
	default:
		return nil, fmt.Errorf("pexels: 不支持的操作 %q", req.Action)
	}
}

func (p *pexelsPlugin) Shutdown() error {
	p.logger.Info("Pexels 插件已关闭")
	return nil
}

// MediaHandler 实现 plugin.MediaHandlerProvider 接口。
func (p *pexelsPlugin) MediaHandler() interface{} {
	return &pexelsMediaHandler{}
}

type pexelsMediaHandler struct{}

func (h *pexelsMediaHandler) Save(ctx context.Context, opts *media.SaveOptions) (string, error) {
	if opts.SourceRefHint == "" {
		return "", fmt.Errorf("pexels: SourceRefHint（CDN URL）不能为空")
	}
	return opts.SourceRefHint, nil
}

func (h *pexelsMediaHandler) Handle(mf *model.MediaFile, w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, mf.SourceRef, http.StatusFound)
}

// ---------- API 数据模型 ----------

type pexelsPhoto struct {
	ID             int    `json:"id"`
	Width          int    `json:"width"`
	Height         int    `json:"height"`
	URL            string `json:"url"`
	Photographer   string `json:"photographer"`
	PhotographerID int    `json:"photographer_id"`
	AvgColor       string `json:"avg_color"`
	Src            struct {
		Original  string `json:"original"`
		Large2x   string `json:"large2x"`
		Large     string `json:"large"`
		Medium    string `json:"medium"`
		Small     string `json:"small"`
		Portrait  string `json:"portrait"`
		Landscape string `json:"landscape"`
		Tiny      string `json:"tiny"`
	} `json:"src"`
	Alt string `json:"alt"`
}

type pexelsSearchResponse struct {
	TotalResults int           `json:"total_results"`
	Page         int           `json:"page"`
	PerPage      int           `json:"per_page"`
	Photos       []pexelsPhoto `json:"photos"`
	NextPage     string        `json:"next_page"`
}

type pexelsVideoFile struct {
	ID       int    `json:"id"`
	Quality  string `json:"quality"`
	FileType string `json:"file_type"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Link     string `json:"link"`
}

type pexelsVideoUser struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type pexelsVideo struct {
	ID          int              `json:"id"`
	Width       int              `json:"width"`
	Height      int              `json:"height"`
	URL         string           `json:"url"`
	Image       string           `json:"image"`
	Duration    float64          `json:"duration"`
	User        pexelsVideoUser  `json:"user"`
	VideoFiles  []pexelsVideoFile `json:"video_files"`
}

type pexelsVideoResponse struct {
	TotalResults int           `json:"total_results"`
	Page         int           `json:"page"`
	PerPage      int           `json:"per_page"`
	Videos       []pexelsVideo `json:"videos"`
	NextPage     string        `json:"next_page"`
}

// ---------- 搜索实现 ----------

func (p *pexelsPlugin) search(ctx *plugin.ActionContext, req *plugin.ActionRequest) (*plugin.ActionResult, error) {
	if p.apiKey == "" {
		return nil, fmt.Errorf("pexels: 未配置 api_key，请在 configs/pexels.yaml 中设置")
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

	apiURL := buildPexelsURL(req.MediaType, req.Query, page, perPage, req.Params)
	p.logger.Debug("Pexels 请求", log.String("url", apiURL))

	p.rateLimit.Wait()

	resp, err := p.doRequest(apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("pexels: API 返回 %d: %s", resp.StatusCode, string(body))
	}

	switch req.MediaType {
	case "video":
		return p.parseVideoResponse(ctx, resp.Body)
	default:
		return p.parseImageResponse(ctx, resp.Body)
	}
}

func (p *pexelsPlugin) doRequest(apiURL string) (*http.Response, error) {
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("pexels: 创建请求失败: %w", err)
	}
	req.Header.Set("Authorization", p.apiKey)
	return p.client.Do(req)
}

// ---------- 图片搜索 ----------

func (p *pexelsPlugin) parseImageResponse(ctx *plugin.ActionContext, body io.Reader) (*plugin.ActionResult, error) {
	var apiResp pexelsSearchResponse
	if err := json.NewDecoder(body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("pexels: 解析响应失败: %w", err)
	}

	items := make([]plugin.ResourceItem, 0, len(apiResp.Photos))
	for _, photo := range apiResp.Photos {
		item, err := p.photoToItem(ctx, photo)
		if err != nil {
			p.logger.Warn("跳过无效结果", log.Int("photo_id", photo.ID), log.ErrorField(err))
			continue
		}
		items = append(items, *item)
	}

	return &plugin.ActionResult{
		Items: items,
		Total: int64(apiResp.TotalResults),
	}, nil
}

func (p *pexelsPlugin) photoToItem(ctx *plugin.ActionContext, photo pexelsPhoto) (*plugin.ResourceItem, error) {
	// 使用 large2x 或 large 尺寸作为展示/下载链接
	fileURL := photo.Src.Large2x
	if fileURL == "" {
		fileURL = photo.Src.Large
	}
	if fileURL == "" {
		fileURL = photo.Src.Original
	}

	mimeType := "image/jpeg"
	filename := fmt.Sprintf("pexels-%d.jpg", photo.ID)

	fileRef, err := ctx.Save(&media.SaveOptions{
		Filename:      filename,
		MIMEType:      mimeType,
		Data:          nil,
		SourceRefHint: fileURL,
	})
	if err != nil {
		return nil, fmt.Errorf("保存文件元数据失败: %w", err)
	}

	title := photo.Alt
	if title == "" {
		title = fmt.Sprintf("Pexels Photo %d", photo.ID)
	}

	return &plugin.ResourceItem{
		FileRef: plugin.FileRef{
			ID:   fileRef.ID,
			URI:  fileRef.URI,
			Type: "image",
		},
		SourceID: fmt.Sprintf("%d", photo.ID),
		Title:    title,
		Metadata: map[string]any{
			"license":      "Pexels License (免费可商用，无需署名)",
			"author":       photo.Photographer,
			"width":        photo.Width,
			"height":       photo.Height,
			"avg_color":    photo.AvgColor,
			"external_url": photo.URL,
			"image_url":    fileURL,
		},
	}, nil
}

// ---------- 视频搜索 ----------

func (p *pexelsPlugin) parseVideoResponse(ctx *plugin.ActionContext, body io.Reader) (*plugin.ActionResult, error) {
	var apiResp pexelsVideoResponse
	if err := json.NewDecoder(body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("pexels: 解析视频响应失败: %w", err)
	}

	items := make([]plugin.ResourceItem, 0, len(apiResp.Videos))
	for _, video := range apiResp.Videos {
		item, err := p.videoToItem(ctx, video)
		if err != nil {
			p.logger.Warn("跳过无效视频", log.Int("video_id", video.ID), log.ErrorField(err))
			continue
		}
		items = append(items, *item)
	}

	return &plugin.ActionResult{
		Items: items,
		Total: int64(apiResp.TotalResults),
	}, nil
}

func (p *pexelsPlugin) videoToItem(ctx *plugin.ActionContext, video pexelsVideo) (*plugin.ResourceItem, error) {
	// 取 HD 或 SD 视频链接
	fileURL := ""
	mimeType := "video/mp4"
	for _, f := range video.VideoFiles {
		if f.Quality == "hd" || f.Quality == "sd" {
			fileURL = f.Link
			if f.FileType != "" {
				mimeType = f.FileType
			}
			break
		}
	}
	if fileURL == "" && len(video.VideoFiles) > 0 {
		fileURL = video.VideoFiles[0].Link
	}
	if fileURL == "" {
		return nil, fmt.Errorf("无可用的视频文件链接")
	}

	filename := fmt.Sprintf("pexels-%d.mp4", video.ID)

	fileRef, err := ctx.Save(&media.SaveOptions{
		Filename:      filename,
		MIMEType:      mimeType,
		Data:          nil,
		SourceRefHint: fileURL,
	})
	if err != nil {
		return nil, fmt.Errorf("保存文件元数据失败: %w", err)
	}

	return &plugin.ResourceItem{
		FileRef: plugin.FileRef{
			ID:   fileRef.ID,
			URI:  fileRef.URI,
			Type: "video",
		},
		SourceID: fmt.Sprintf("%d", video.ID),
		Title:    fmt.Sprintf("Pexels Video %d by %s", video.ID, video.User.Name),
		Metadata: map[string]any{
			"license":      "Pexels License (免费可商用，无需署名)",
			"author":       video.User.Name,
			"width":        video.Width,
			"height":       video.Height,
			"duration_sec": video.Duration,
			"thumbnail":    video.Image,
			"external_url": video.URL,
			"video_url":    fileURL,
		},
	}, nil
}

// ---------- URL 构建 ----------

func buildPexelsURL(mediaType, query string, page, perPage int, params map[string]any) string {
	q := url.Values{}
	q.Set("query", query)
	q.Set("page", strconv.Itoa(page))
	q.Set("per_page", strconv.Itoa(perPage))

	if params != nil {
		for _, key := range []string{"orientation", "size", "color", "locale"} {
			if v, ok := params[key].(string); ok && v != "" {
				q.Set(key, v)
			}
		}
	}

	baseURL := searchImageURL
	if mediaType == "video" {
		baseURL = searchVideoURL
	}
	return baseURL + "?" + q.Encode()
}

// ---------- 工具函数 ----------

var _ = strings.TrimSpace // 保留 import
