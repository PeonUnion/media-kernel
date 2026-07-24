package media

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/peon-union/media-kernel/internal/log"
	"github.com/peon-union/media-kernel/internal/model"
	"github.com/peon-union/media-kernel/internal/repository"
)

// Dispatcher 按 PluginChannel 分发 Save 和 Handle。
// 核心不做任何决策——找到 handler 后全权委托。
type Dispatcher struct {
	registry  map[string]MediaHandler
	mediaRepo *repository.MediaFileRepository
	logger    log.Logger
}

// NewDispatcher 创建分发器。
func NewDispatcher(mediaRepo *repository.MediaFileRepository, logger log.Logger) *Dispatcher {
	return &Dispatcher{
		registry:  make(map[string]MediaHandler),
		mediaRepo: mediaRepo,
		logger:    logger.With(log.String("component", "media")),
	}
}

// Register 注册渠道的媒体处理器。
func (d *Dispatcher) Register(channel string, handler MediaHandler) {
	if handler == nil {
		return
	}
	d.registry[channel] = handler
	d.logger.Info("媒体处理器已注册", log.String("channel", channel))
}

// Save 按 channel 分发保存请求。
// Dispatcher 生成 UUID，调用 handler.Save 获取 SourceRef，创建 MediaFile 记录。
func (d *Dispatcher) Save(ctx context.Context, channel string, opts *SaveOptions) (*FileRef, error) {
	handler := d.lookup(channel)
	if handler == nil {
		return nil, fmt.Errorf("无可用处理器 (channel=%q)", channel)
	}

	sourceRef, err := handler.Save(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("handler.Save 失败: %w", err)
	}

	uid := uuid.New().String()
	if sourceRef == "" {
		sourceRef = fmt.Sprintf("media/%s/%s", uid, opts.Filename)
	}

	now := time.Now().UTC()
	mf := &model.MediaFile{
		ID:            uid,
		Filename:      opts.Filename,
		MIMEType:      opts.MIMEType,
		PluginChannel: channel,
		SourceRef:     sourceRef,
		CreatedAt:     now,
	}
	if err := d.mediaRepo.Create(mf); err != nil {
		return nil, fmt.Errorf("创建 MediaFile 失败: %w", err)
	}

	return &FileRef{
		ID:   uid,
		URI:  fmt.Sprintf("media://%s", uid),
		Type: detectType(opts.MIMEType),
	}, nil
}

// ServeHTTP 处理 /media/{type}/{id}，按 PluginChannel 分发到对应 handler。
func (d *Dispatcher) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/media/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	mediaID := parts[1]

	d.logger.Info("媒体资源请求", log.String("id", mediaID))

	mf, err := d.mediaRepo.FindByID(mediaID)
	if err != nil {
		d.logger.Warn("媒体资源未找到", log.String("id", mediaID))
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	handler := d.lookup(mf.PluginChannel)
	if handler == nil {
		d.logger.Error("无可用处理器", log.String("channel", mf.PluginChannel))
		http.Error(w, "No handler available", http.StatusInternalServerError)
		return
	}
	handler.Handle(mf, w, r)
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

func (d *Dispatcher) lookup(channel string) MediaHandler {
	if h, ok := d.registry[channel]; ok {
		return h
	}
	if h, ok := d.registry[""]; ok {
		return h
	}
	return nil
}
