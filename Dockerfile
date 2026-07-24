# ============================================================
# Stage 1: 构建前端
# ============================================================
FROM node:22-alpine AS frontend

WORKDIR /build/web
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN corepack enable && pnpm install --frozen-lockfile

COPY web/ ./
RUN corepack enable && pnpm build

# ============================================================
# Stage 2: 编译 Go 服务端（嵌入前端 dist）
# ============================================================
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache gcc musl-dev ca-certificates

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY --from=frontend /build/web/dist ./internal/web/dist/

ARG VERSION=unknown
ARG COMMIT=unknown
RUN CGO_ENABLED=0 go build \
    -ldflags "-X main.version=${VERSION} -X main.commit=${COMMIT}" \
    -o /build/media-kernel \
    ./cmd/server/

# ============================================================
# Stage 3: 最小运行镜像（服务端）
# ============================================================
FROM scratch

# 重新声明构建参数（多阶段构建中 ARG 是 stage 作用域）
ARG VERSION=unknown
ARG COMMIT=unknown

# 从 builder 复制 CA 证书，使 HTTPS 请求正常工作
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# 二进制置于 /app 下
COPY --from=builder /build/media-kernel /app/media-kernel

# 镜像元数据 Labels
LABEL org.opencontainers.image.title="media-kernel"
LABEL org.opencontainers.image.description="多媒体资源插件化检索与生成系统"
LABEL org.opencontainers.image.version="${VERSION}"
LABEL org.opencontainers.image.revision="${COMMIT}"
LABEL org.opencontainers.image.source="https://github.com/PeonUnion/media-kernel"
LABEL org.opencontainers.image.licenses="GPL-3.0"

# 数据目录，供用户挂载 volume
#   docker run -v /host/data:/data ...
#   --data-dir /data 自动创建 config/ db/ logs/ storage/
WORKDIR /data

EXPOSE 8080
VOLUME ["/data"]
ENTRYPOINT ["/app/media-kernel"]
CMD ["--data-dir", "/data"]
