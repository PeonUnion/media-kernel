.PHONY: all build frontend clean run dev

# 构建全部（前端 + 后端）
all: frontend build

# 编译 Go 后端
build:
	CGO_ENABLED=0 go build \
		-ldflags "-X main.version=$$(git describe --tags --always 2>/dev/null || echo dev) -X main.commit=$$(git rev-parse --short HEAD 2>/dev/null || echo unknown)" \
		-o ./bin/media-kernel ./cmd/server/

# 编译 CLI 工具
build-cli:
	CGO_ENABLED=0 go build \
		-ldflags "-X main.version=$$(git describe --tags --always 2>/dev/null || echo dev) -X main.commit=$$(git rev-parse --short HEAD 2>/dev/null || echo unknown)" \
		-o ./bin/media-cli ./cmd/cli/

# 编译全部二进制
build-all: build build-cli

# 构建前端并复制到 embed 目录
frontend:
	cd web && pnpm install && pnpm build
	rm -rf internal/web/dist
	cp -r web/dist internal/web/dist

# 开发模式：仅启动后端
run:
	CGO_ENABLED=0 go run ./cmd/server/

# 指定 data-dir 启动
run-with-dir:
	@mkdir -p dev-data
	CGO_ENABLED=0 go run ./cmd/server/ --data-dir ./dev-data

# 启动前端开发服务器
dev-frontend:
	cd web && pnpm dev

# 🔥 开发模式：同时启动前后端，日志输出到前台
# 自动杀掉上一次的进程（基于 .dev.pid），按 Ctrl+C 统一关闭
dev:
	./dev.sh

# 清理
clean:
	rm -rf bin/ internal/web/dist/ web/dist/ web/node_modules/ dev-data/ .dev.pid
