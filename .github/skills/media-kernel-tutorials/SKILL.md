---
name: media-kernel-tutorials
description: "Use when: user asks for tutorial, guide, or help with media-kernel CLI commands, API usage, plugin development, admin setup, or SDK usage; user wants to learn how to use media-kernel or needs step-by-step instructions"
---

# media-kernel 教程

本技能提供 media-kernel 的教程文档路径，可按需阅读。

## 教程列表

| 教程 | 文件 | 适用场景 |
|------|------|----------|
| CLI 快速开始 | `docs/tutorials/cli-quickstart.md` | 安装、初始化配置、搜索/下载命令 |
| API 参考 | `docs/tutorials/api-reference.md` | REST API 端点、认证、请求示例 |
| 插件开发 | `docs/tutorials/plugin-development.md` | 开发新插件、实现 Plugin 接口 |
| 管理员指南 | `docs/tutorials/admin-setup.md` | 首次启动、创建 API Key、插件配置 |
| SDK 使用 | `docs/tutorials/sdk-usage.md` | Go SDK 客户端用法 |

## 快速参考

- CLI 初始化认证：`media-cli init --endpoint <url> --password <pwd>` 或 `--api-key <key>`
- 首次启动自动生成管理员密码（查看 stdout）
- 插件配置使用标准 YAML，自动拍平嵌套结构
