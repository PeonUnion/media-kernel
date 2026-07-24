package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/peon-union/media-kernel/internal/core"
)

// 编译时注入：go build -ldflags "-X main.version=${VERSION} -X main.commit=${COMMIT}"
var (
	version = "dev"
	commit  = "unknown"
)

func main() {
	var dataDir string
	flag.StringVar(&dataDir, "data-dir", "", "运行数据目录（自动创建 config/logs/db 子目录）")
	flag.Parse()

	// 若指定了 data-dir，初始化目录结构
	if dataDir != "" {
		absDir, err := filepath.Abs(dataDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "获取 data-dir 绝对路径失败: %v\n", err)
			os.Exit(1)
		}
		dataDir = absDir

		dirs := []string{
			filepath.Join(dataDir, "config"),
			filepath.Join(dataDir, "config", "plugins"),
			filepath.Join(dataDir, "logs"),
			filepath.Join(dataDir, "db"),
			filepath.Join(dataDir, "storage"),
		}
		for _, d := range dirs {
			if err := os.MkdirAll(d, 0755); err != nil {
				fmt.Fprintf(os.Stderr, "创建目录 %s 失败: %v\n", d, err)
				os.Exit(1)
			}
		}
		fmt.Printf("📂 数据目录: %s\n", dataDir)
	}

	// 创建并初始化内核
	kernel, err := core.NewKernel(dataDir, core.WithVersion(version, commit))
	if err != nil {
		fmt.Fprintf(os.Stderr, "创建内核失败: %v\n", err)
		os.Exit(1)
	}

	// 执行初始化流程
	if err := kernel.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "初始化失败: %v\n", err)
		os.Exit(1)
	}

	// 启动系统服务（根据配置选择 MCP Stdio / SSE / REST）
	go func() {
		if err := kernel.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "运行失败: %v\n", err)
			os.Exit(1)
		}
	}()

	// 等待中断信号
	kernel.WaitForSignal()

	// 优雅关闭
	kernel.Shutdown()
}
