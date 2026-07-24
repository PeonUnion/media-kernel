# 管理员指南

## 首次启动

```bash
# 启动服务（首次运行自动生成管理员密码）
./bin/media-kernel --data-dir ./my-data

# 从启动日志中找到管理员密码
# ========================================
# 管理员账户已初始化！
# 用户名: admin
# 密码: !ZxY&JS2=Vvt64-pp@HgNalpsQf@qwpT
# ========================================
```

## 创建 API Key

### 通过 API 创建

```bash
# 先登录获取 Token
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"你的密码"}'

# 用 Token 创建 API Key
curl -X POST http://localhost:8080/api/v1/apikeys \
  -H "Authorization: Bearer <token>" \
  -H 'Content-Type: application/json' \
  -d '{"description":"开发环境"}'
```

### 通过 CLI 创建

```bash
# 初始化配置（登录）
./bin/media-cli init --endpoint http://localhost:8080 --password "你的密码"

# 创建 API Key（需要先登录）
curl -X POST http://localhost:8080/api/v1/apikeys \
  -H "Authorization: Bearer $(cat ~/.config/media-kernel/config.yaml | grep token | cut -d' ' -f2)" \
  -H 'Content-Type: application/json' \
  -d '{"description":"cli-key"}'
```

## 配置 API Key

编辑 `configs/pixabay.yaml`（从 `.example` 复制）：

```bash
cp configs/pixabay.yaml.example configs/pixabay.yaml
# 编辑填入 API Key
```

Pixabay API Key 免费获取：https://pixabay.com/api/docs/

## 禁用插件

在主配置 `config.yaml` 中：

```yaml
plugins:
  disabled:
    - pixabay
```
