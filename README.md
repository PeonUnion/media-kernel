# Media Kernel

**多媒体资源插件化检索与生成系统** —— 微内核架构，统一网关接入第三方免费资源检索与 AI 生成能力。

---

## 目录

- [快速开始](#快速开始)
- [架构概览](#架构概览)
- [配置说明](#配置说明)
- [CLI 使用教程](#cli-使用教程)
- [API 参考](#api-参考)
- [Web 界面](#web-界面)
- [SDK 使用](#sdk-使用)
- [插件开发](#插件开发)
- [项目结构](#项目结构)

---

## 快速开始

### 前置要求

- Go 1.22+
- Node.js 20+ 、pnpm （前端构建）

### 编译与启动

```bash
# 1. 编译
make all

# 2. 首次启动（自动生成管理员密码）
./bin/media-kernel --data-dir ./my-data

# 3. 从启动日志中找到管理员密码
# 输出示例：
# ========================================
# 管理员账户已初始化！
# 用户名: admin
# 密码: !ZxY&JS2=Vvt64-pp@HgNalpsQf@qwpT
# ========================================

# 4. 打开浏览器
# 访问 http://localhost:8080
# 用 admin / 上述密码 登录
```

### 一键开发

```bash
make dev
```

自动启动 Go 后端（:8080）+ Vite 前端（:5173），Ctrl+C 统一关闭。

---

## 架构概览

```
用户接入层     Embedded Web    REST API    MCP Server    CLI
                    │            │            │          │
系统内核         插件管理器 ─ 认证中间件 ─ 路由分发器
                    │
系统抽象层     MediaHandler ←── Dispatcher ─── Plugin 接口
                    │
基础设施层     SystemHandler    PixabayHandler  自定义插件...
              (local / s3)     (302 redirect)
```

### 核心概念

| 概念 | 说明 |
|------|------|
| **Dispatcher** | 按 `PluginChannel` 分发 Save 和 Handle，核心不做决策 |
| **MediaHandler** | 固定 `Save` + `Handle` 两个方法，全权处理数据 |
| **SystemHandler** | 内置默认 handler，支持 local/S3 |
| **Plugin** | `Init` / `Manifest` / `Execute` / `Shutdown` |

### 请求流程

```
搜索：Plugin.Execute() → Dispatcher.Save(channel, opts)
      → handler.Save() 返回 SourceRef
      → Dispatcher 创建 MediaFile 记录

访问：/media/{type}/{id} → Dispatcher.ServeHTTP(w, r)
      → 查 MediaFile → 找 handler → handler.Handle() 全权处理
```

---

## 配置说明

### `--data-dir` 目录结构

```
my-data/
├── config/
│   ├── config.yaml
│   └── plugins/pixabay.yaml
├── db/media.db
├── logs/media-kernel.log
└── storage/
```

### 插件配置

插件配置文件为标准 YAML 格式，使用 `gopkg.in/yaml.v3` 解析，支持任意嵌套结构。

```bash
cp configs/pixabay.yaml.example configs/pixabay.yaml
# 编辑填入 API Key
```

`configs/pixabay.yaml`：
```yaml
credentials:
  api_key: "你的 Pixabay API Key"
```

从 [pixabay.com/api/docs](https://pixabay.com/api/docs/) 免费注册获取。

### 禁用插件

在主配置 `config.yaml` 中通过 `plugins.disabled` 列表禁用不需要的插件：

```yaml
plugins:
  disabled:
    - pixabay
```

禁用的插件不会注册到分发器，也不会出现在前端渠道列表中。

---

## 教程

详细的使用教程已拆分到独立的文档，参见：

| 教程 | 说明 |
|------|------|
| 📖 [CLI 快速开始](docs/tutorials/cli-quickstart.md) | 安装、初始化、搜索/下载 |
| 📖 [API 参考](docs/tutorials/api-reference.md) | 端点列表、认证、请求示例 |
| 📖 [插件开发](docs/tutorials/plugin-development.md) | Plugin 接口、注册、最佳实践 |
| 📖 [管理员指南](docs/tutorials/admin-setup.md) | 首次启动、API Key 管理 |
| 📖 [SDK 使用](docs/tutorials/sdk-usage.md) | Go SDK 客户端用法 |

## Web 界面

访问 `http://localhost:8080`，首次使用流程：

```
1. 启动服务 → 复制日志中的管理员密码
2. 打开浏览器 → 输入 admin / 密码 → 登录
3. 配置渠道 API Key（界面按钮或编辑配置文件）
4. 选择渠道 pixabay → 输入关键词 → 搜索
5. 点击搜索结果 → 预览大图 / 播放
```

### 功能

- 搜索面板：渠道选择 → 关键词 → 自定义参数（插件动态注册）
- 生成面板：提示词 → 高级参数（尺寸/时长/音色）
- 结果网格：渐进加载缩略图，避免 CDN 429
- 预览模态框：图片/音频/视频
- API Key 管理

---

## 项目结构

```
cmd/server/main.go           # 服务端入口
cmd/cli/main.go              # CLI 入口
internal/
├── auth/                    # JWT + API Key 认证
├── cli/cmd/                 # CLI 命令
├── config/                  # 配置加载 (Viper)
├── core/                    # 内核生命周期
├── log/                     # 日志门面 (Zap)
├── mcp/                     # MCP 协议集成
├── media/                   # 分发器 + handlers
├── model/                   # GORM 模型
├── plugin/                  # 插件接口
│   └── pixabay/             # Pixabay 插件
├── ratelimit/               # 令牌桶限流
├── repository/              # 仓储层
├── router/                  # HTTP 路由
├── sdk/                     # Go SDK
└── web/                     # Go embed 前端
web/                         # Vue 3 + Element Plus
configs/                     # 插件配置模板
```

---

## 许可证

Apache License 2.0