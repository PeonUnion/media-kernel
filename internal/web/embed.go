package web

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
)

// Dist 嵌入编译后的前端静态资源。
// 构建前需在 web/ 目录执行 pnpm build。
//
//go:embed dist/*
var Dist embed.FS

// DistFS 返回嵌入的 dist 子文件系统。
func DistFS() (fs.FS, error) {
	return fs.Sub(Dist, "dist")
}

// DistDir 返回 dist 目录的路径（用于开发模式）。
// 若 dist 目录存在则返回其路径，否则返回空字符串。
func DistDir() string {
	candidates := []string{"web/dist", "../web/dist"}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && info.IsDir() {
			abs, _ := filepath.Abs(c)
			return abs
		}
	}
	return ""
}
