package media

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/peon-union/media-kernel/internal/log"
	"github.com/peon-union/media-kernel/internal/model"
)

// SystemHandler 内置默认处理器（channel=""）。
type SystemHandler struct {
	backend   string // "local" 或 "s3"
	localPath string
	s3        *s3Client
	logger    log.Logger
}

type s3Client struct{ bucket string }

func NewSystemHandler(backend, localPath string, logger log.Logger) *SystemHandler {
	h := &SystemHandler{backend: backend, localPath: localPath, logger: logger.With(log.String("handler", "system"))}
	if backend == "s3" {
		h.s3 = &s3Client{bucket: "media-bucket"}
	}
	return h
}

func (h *SystemHandler) Save(ctx context.Context, opts *SaveOptions) (string, error) {
	uid := uuid.New().String()
	sourceRef := filepath.Join("media", uid, opts.Filename)

	if opts.Data != nil {
		switch h.backend {
		case "s3":
			h.logger.Info("S3 写入（骨架）", log.String("key", sourceRef))
		default:
			fullPath := filepath.Join(h.localPath, sourceRef)
			if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
				return "", fmt.Errorf("创建目录失败: %w", err)
			}
			f, err := os.Create(fullPath)
			if err != nil {
				return "", fmt.Errorf("创建文件失败: %w", err)
			}
			defer f.Close()
			io.Copy(f, opts.Data)
		}
	}

	// 返回 sourceRef，Dispatcher 会创建 MediaFile
	return sourceRef, nil
}

func (h *SystemHandler) Handle(mf *model.MediaFile, w http.ResponseWriter, r *http.Request) {
	switch h.backend {
	case "s3":
		// TODO: 生成 S3 预签名 URL → 302 重定向
		http.Error(w, "S3 not implemented", http.StatusNotImplemented)
	default:
		fullPath := filepath.Join(h.localPath, mf.SourceRef)
		f, err := os.Open(fullPath)
		if err != nil {
			h.logger.Error("文件打开失败", log.String("path", fullPath))
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}
		defer f.Close()

		w.Header().Set("Content-Type", mf.MIMEType)
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.WriteHeader(http.StatusOK)
		io.Copy(w, f)
	}
}
