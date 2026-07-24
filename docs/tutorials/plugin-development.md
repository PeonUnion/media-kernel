# 插件开发指南

## 接口概览

每个插件需要实现 `plugin.Plugin` 接口，并可选实现 `plugin.MediaHandlerProvider`：

```go
type Plugin interface {
    Init(config map[string]interface{}, logger log.Logger) error
    Manifest() Manifest
    Execute(ctx *ActionContext, req *ActionRequest) (*ActionResult, error)
    Shutdown() error
}
```

## Manifest

```go
type Manifest struct {
    Name                string     // 唯一名称，也是 channel
    Version             string
    Channel             string
    SupportedActions    []string   // "search"、"generate"
    SupportedMediaTypes []string   // "image"、"audio"、"video"
    Params              []ParamDef // 自定义参数（前端自动渲染）
}
```

## ActionContext.Save

```go
// ctx.Save(opts) 通过 Dispatcher 保存资源
func (ctx *ActionContext) Save(opts *media.SaveOptions) (*media.FileRef, error)

type SaveOptions struct {
    Filename      string
    MIMEType      string
    Data          io.Reader          // nil 表示仅记录外部引用
    SourceRefHint string             // handler 自行解释（CDN URL 等）
    Metadata      map[string]string
}
```

## 完整示例

参考内置的 Pixabay 插件：`internal/plugin/pixabay/plugin.go`

### 最小骨架

```go
package myplugin

import (
    "github.com/peon-union/media-kernel/internal/log"
    "github.com/peon-union/media-kernel/internal/media"
    "github.com/peon-union/media-kernel/internal/plugin"
)

type myPlugin struct{}

func New() plugin.Plugin { return &myPlugin{} }

func (p *myPlugin) Init(config map[string]interface{}, logger log.Logger) error {
    // 读取配置：config["api_key"]
    return nil
}

func (p *myPlugin) Manifest() plugin.Manifest {
    return plugin.Manifest{
        Name: "myplugin", Version: "1.0.0", Channel: "myplugin",
        SupportedActions:    []string{"search"},
        SupportedMediaTypes: []string{"image"},
        Params: []plugin.ParamDef{
            {Name: "color", Label: "颜色", Type: "string"},
        },
    }
}

func (p *myPlugin) Execute(ctx *plugin.ActionContext, req *plugin.ActionRequest) (*plugin.ActionResult, error) {
    // 调用外部 API
    fileRef, _ := ctx.Save(&media.SaveOptions{
        Filename: "result.jpg", MIMEType: "image/jpeg",
        SourceRefHint: "https://cdn.example.com/img.jpg",
    })
    return &plugin.ActionResult{Items: []plugin.ResourceItem{{
        FileRef: plugin.FileRef{ID: fileRef.ID, Type: fileRef.Type},
        Title:   "My Image",
    }}}, nil
}

func (p *myPlugin) Shutdown() error { return nil }
```

### 注册 MediaHandler（可选）

实现 `plugin.MediaHandlerProvider` 接口，让插件处理资源访问：

```go
func (p *myPlugin) MediaHandler() interface{} {
    return &myHandler{}
}

type myHandler struct{}

func (h *myHandler) Save(ctx context.Context, opts *media.SaveOptions) (string, error) {
    return opts.SourceRefHint, nil // 原样返回 CDN URL
}

func (h *myHandler) Handle(mf *model.MediaFile, w http.ResponseWriter, r *http.Request) {
    http.Redirect(w, r, mf.SourceRef, http.StatusFound) // 302 跳转
}
```

### 注册到系统

在 `internal/core/kernel.go` 的 `initPlugins()` 中添加：

```go
builtinPlugins := []plugin.Plugin{
    pixabay.New(),
    myplugin.New(), // ← 添加
}
```

## 配置模板

创建 `configs/myplugin.yaml.example`：

```yaml
credentials:
  api_key: "你的 API Key"
```
