# CLI 快速开始

## 安装

```bash
# 从 GitHub Release 下载对应平台的二进制
# 或自行编译
make build-cli
./bin/media-cli --help
```

## 初始化配置

```bash
# 方式一：使用用户名密码（自动获取 Token）
./bin/media-cli init \
  --endpoint http://localhost:8080 \
  --username admin \
  --password "你的密码"

# 方式二：使用 API Key
./bin/media-cli init \
  --endpoint http://localhost:8080 \
  --api-key "sk-xxx"
```

配置文件默认存储在 `~/.config/media-kernel/config.yaml`，可通过 `--config` 指定：

```bash
./bin/media-cli --config ./my-config.yaml init --endpoint http://... --password "xxx"
```

## 常用命令

### 搜索资源

```bash
./bin/media-cli search "sunset" \
  --channel pixabay \
  --media-type image

# JSON 输出（便于 AI 解析）
./bin/media-cli search "cat" --channel pixabay --media-type image --json
```

### 下载资源

```bash
./bin/media-cli download "资源ID" --type image -o ./cat.jpg
```

### 管理配置

```bash
# 查看配置
./bin/media-cli config get api-url

# 修改配置
./bin/media-cli config set api-url http://192.168.1.100:8080
./bin/media-cli config set api-key sk-xxx
```

### 登录

```bash
./bin/media-cli login "你的密码"
```

### 修改密码

```bash
# 交互式输入
./bin/media-cli passwd

# 直接指定
./bin/media-cli passwd --old-password "旧密码" --new-password "新密码"
```

## action-id 工作流

每次操作会生成唯一 `action_id`，状态写入 `/tmp/media-kernel/{action_id}.json`，操作完成后自动清除。便于 AI Agent 追踪异步任务。

```bash
# 查看操作状态
cat /tmp/media-kernel/*.json
```
