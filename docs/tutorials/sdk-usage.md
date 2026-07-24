# SDK 使用

## 安装

```go
import "github.com/peon-union/media-kernel/internal/sdk"
```

## 创建客户端

```go
// 使用 Token 认证
client := sdk.NewHTTPClient("http://localhost:8080",
    sdk.WithToken("your-jwt-token"),
)

// 使用 API Key 认证
client := sdk.NewHTTPClient("http://localhost:8080",
    sdk.WithAPIKey("sk-xxx"),
)
```

## 方法列表

```go
// 搜索资源
result, _ := client.Search(ctx, &sdk.SearchRequest{
    Channel: "pixabay", MediaType: "image", Query: "sunset",
})

// 生成内容
result, _ := client.Generate(ctx, &sdk.GenerateRequest{
    Channel: "openrouter", MediaType: "image", Prompt: "a cute cat",
})

// 登录
resp, _ := client.Login(ctx, &sdk.LoginRequest{
    Username: "admin", Password: "your-password",
})

// 创建 API Key（需管理员 Token）
resp, _ := client.CreateAPIKey(ctx, &sdk.CreateAPIKeyRequest{
    Description: "dev-key",
})

// 查看 API Key 列表
keys, _ := client.ListAPIKeys(ctx)

// 获取渠道列表
channels, _ := client.Channels(ctx)

// 健康检查
health, _ := client.Health(ctx)

// 修改密码
resp, _ := client.ChangePassword(ctx, &sdk.ChangePasswordRequest{
    OldPassword: "旧密码",
    NewPassword: "新密码",
})
```
