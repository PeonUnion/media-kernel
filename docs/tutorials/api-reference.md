# API 参考

所有 API 地址：`http://localhost:8080/api/v1`

## 认证

```bash
# 登录获取 JWT Token
curl -X POST /api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"你的密码"}'

# 后续请求携带 Token
curl /api/v1/media/search \
  -H "Authorization: Bearer <token>" \
  -G --data-urlencode "channel=pixabay" \
  --data-urlencode "media_type=image" \
  --data-urlencode "query=cat"
```

## 端点

| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| GET | `/api/v1/health` | 否 | 健康检查 |
| POST | `/api/v1/auth/login` | 否 | 登录 |
| GET | `/api/v1/channels` | 否 | 渠道列表（含参数定义） |
| GET | `/api/v1/media/search` | 是 | 搜索资源 |
| POST | `/api/v1/media/generate` | 是 | 生成内容 |
| PUT | `/api/v1/auth/password` | 是 | 修改密码 |
| POST | `/api/v1/apikeys` | 是(管理员) | 创建 API Key |
| GET | `/api/v1/apikeys` | 是 | 查看 API Key 列表 |
| GET | `/media/{type}/{id}` | 否 | 资源访问（302/流式） |

## 搜索参数

| 参数 | 说明 |
|------|------|
| channel | 渠道名称（必填） |
| media_type | image/audio/video（必填） |
| query | 关键词（必填） |
| page/per_page | 分页 |
| *自定义* | 见 channels 接口返回的 params |

## 创建 API Key

```bash
# 需要管理员权限（JWT Token）
curl -X POST /api/v1/apikeys \
  -H "Authorization: Bearer <token>" \
  -H 'Content-Type: application/json' \
  -d '{"description":"my-key"}'

# 响应
{
  "api_key": "A1b2C3d4E5f6G7h8I9j0K1l2M3n4O5p6Q7r8S9t0U1v2W3x4Y5z6",
  "description": "my-key"
}
```

## 响应格式

```json
{
  "items": [
    {
      "file_ref": { "id": "uuid", "uri": "media://uuid", "type": "image" },
      "source_id": "12345",
      "title": "Sunset",
      "metadata": { "license": "CC0", "author": "John" }
    }
  ],
  "total": 42
}
```
