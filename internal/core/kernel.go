package core

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/peon-union/media-kernel/internal/auth"
	"github.com/peon-union/media-kernel/internal/config"
	"github.com/peon-union/media-kernel/internal/log"
	"github.com/peon-union/media-kernel/internal/mcp"
	"github.com/peon-union/media-kernel/internal/media"
	"github.com/peon-union/media-kernel/internal/model"
	"github.com/peon-union/media-kernel/internal/plugin"
	"github.com/peon-union/media-kernel/internal/plugin/pexels"
	"github.com/peon-union/media-kernel/internal/plugin/pixabay"
	"github.com/peon-union/media-kernel/internal/plugin/unsplash"
	"github.com/peon-union/media-kernel/internal/repository"
	"github.com/peon-union/media-kernel/internal/router"
	"gopkg.in/yaml.v3"
	"gorm.io/gorm"
)

// KernelOption 内核配置选项。
type KernelOption func(*Kernel)

// WithVersion 设置版本信息。
func WithVersion(version, commit string) KernelOption {
	return func(k *Kernel) {
		k.version = version
		k.commit = commit
	}
}

// Kernel 系统内核。
type Kernel struct {
	version      string
	commit       string
	cfg          *config.Config
	logger       log.Logger
	db           *gorm.DB
	authMgr      *auth.Manager
	pluginMgr    *plugin.Manager
	mediaHandler *media.Dispatcher
	mcpServer    *mcp.Server
	router       *router.Router
	httpSrv      *http.Server
}

func NewKernel(dataDir string, opts ...KernelOption) (*Kernel, error) {
	k := &Kernel{}
	for _, opt := range opts {
		opt(k)
	}
	cfg, err := config.Load(dataDir)
	if err != nil {
		return nil, fmt.Errorf("加载配置失败: %w", err)
	}
	k.cfg = cfg

	logger, err := log.NewZapLogger(cfg.Log.Level, "json", cfg.Log.OutputPaths)
	if err != nil {
		return nil, fmt.Errorf("初始化日志失败: %w", err)
	}
	k.logger = logger
	k.logger.Info("配置已加载")
	return k, nil
}

func (k *Kernel) Init() error {
	if err := k.initDatabase(); err != nil {
		return fmt.Errorf("初始化数据库失败: %w", err)
	}
	if err := k.initAuth(); err != nil {
		return fmt.Errorf("初始化认证失败: %w", err)
	}
	if err := k.initMediaDispatcher(); err != nil {
		return fmt.Errorf("初始化媒体分发器失败: %w", err)
	}
	if err := k.initPlugins(); err != nil {
		return fmt.Errorf("初始化插件失败: %w", err)
	}
	if err := k.initMCPServer(); err != nil {
		return fmt.Errorf("初始化 MCP 失败: %w", err)
	}
	k.initRouter()
	return nil
}

// initDatabase 初始化 Pure-Go SQLite 连接。
func (k *Kernel) initDatabase() error {
	dbDir := dirFromDSN(k.cfg.Database.DSN)
	if dbDir != "" {
		os.MkdirAll(dbDir, 0755)
	}
	gormLog := log.NewGORMLogger(k.logger, 200*time.Millisecond)
	db, err := gorm.Open(sqlite.Open(k.cfg.Database.DSN), &gorm.Config{
		Logger: gormLog, SkipDefaultTransaction: true, PrepareStmt: true,
	})
	if err != nil {
		return fmt.Errorf("打开数据库连接失败: %w", err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(k.cfg.Database.MaxOpenConns)
	sqlDB.SetMaxIdleConns(k.cfg.Database.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Hour)
	db.AutoMigrate(&model.User{}, &model.APIKey{}, &model.MediaFile{}, &model.PluginRegistry{}, &model.SystemSetting{})
	k.db = db
	k.logger.Info("数据库已初始化")
	return nil
}

// initAuth 初始化认证管理器。
func (k *Kernel) initAuth() error {
	k.authMgr = auth.NewManager(
		repository.NewUserRepository(k.db),
		repository.NewAPIKeyRepository(k.db),
		repository.NewSettingRepository(k.db),
		k.logger,
	)
	password, _ := k.authMgr.InitializeAdmin()
	if password != "" {
		k.logger.Info("管理员初始密码已生成")
	}
	return nil
}

// initMediaDispatcher 创建媒体分发器，注册 SystemHandler（channel=""）。
func (k *Kernel) initMediaDispatcher() error {
	mediaRepo := repository.NewMediaFileRepository(k.db)
	k.mediaHandler = media.NewDispatcher(mediaRepo, k.logger)
	sysHandler := media.NewSystemHandler(k.cfg.Storage.Type, k.cfg.Storage.LocalPath, k.logger)
	k.mediaHandler.Register("", sysHandler)
	return nil
}

// initPlugins 加载并初始化插件。
func (k *Kernel) initPlugins() error {
	k.pluginMgr = plugin.NewManager(
		repository.NewPluginRegistryRepository(k.db),
		k.mediaHandler,
		k.logger,
	)

	builtinPlugins := []plugin.Plugin{
		pixabay.New(),
		pexels.New(),
		unsplash.New(),
	}
	pluginConfigs := make(map[string]map[string]interface{})

	for _, p := range builtinPlugins {
		name := p.Manifest().Name

		// 检查插件是否在禁用列表中
		if k.cfg.Plugins.IsPluginDisabled(name) {
			k.logger.Info("插件已被禁用，跳过", log.String("plugin", name))
			continue
		}

		cfg := readPluginConfigYAML(name, k.cfg.Plugins.ConfigsDir)

		if err := k.pluginMgr.Register(p); err != nil {
			k.logger.Warn("注册插件失败", log.String("plugin", name), log.ErrorField(err))
			continue
		}
		pluginConfigs[name] = cfg

		if mhp, ok := p.(plugin.MediaHandlerProvider); ok {
			if mh := mhp.MediaHandler(); mh != nil {
				if h, ok := mh.(media.MediaHandler); ok {
					k.mediaHandler.Register(name, h)
				}
			}
		}
	}

	if err := k.pluginMgr.InitializePlugins(pluginConfigs); err != nil {
		k.logger.Warn("部分插件初始化失败", log.ErrorField(err))
	}
	return nil
}

// readPluginConfigYAML 使用标准 YAML 解析插件配置文件。
func readPluginConfigYAML(name, configsDir string) map[string]interface{} {
	paths := []string{
		filepath.Join(configsDir, name+".yaml"),
		filepath.Join(".", "configs", name+".yaml"),
	}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var raw map[string]interface{}
		if err := yaml.Unmarshal(data, &raw); err != nil {
			continue
		}
		// 将嵌套结构拍平为单层 map，便于插件通过 config["api_key"] 直接取值
		// 支持 credentials.api_key 的写法
		flat := make(map[string]interface{})
		flattenYAML(raw, "", flat)
		return flat
	}
	return make(map[string]interface{})
}

// flattenYAML 将嵌套的 YAML map 拍平，同时保留完整路径键和叶子短键。
// 如 {credentials: {api_key: xxx}} → result["credentials.api_key"] 和 result["api_key"]
func flattenYAML(input map[string]interface{}, prefix string, result map[string]interface{}) {
	for k, v := range input {
		fullKey := k
		if prefix != "" {
			fullKey = prefix + "." + k
		}
		if sub, ok := v.(map[string]interface{}); ok {
			flattenYAML(sub, fullKey, result)
		} else {
			result[fullKey] = v
			// 叶子节点同时以短键名注册（便于插件直接通过 config["api_key"] 取值）
			if prefix != "" {
				if _, exists := result[k]; !exists {
					result[k] = v
				}
			}
		}
	}
}

func (k *Kernel) initMCPServer() error {
	if !k.cfg.MCP.Enabled {
		return nil
	}
	k.mcpServer = mcp.NewServer(k.pluginMgr, k.authMgr, &k.cfg.MCP, k.logger)
	return nil
}

func (k *Kernel) initRouter() {
	jwtSecret, err := k.authMgr.InitJWTSecret()
	if err != nil {
		k.logger.Warn("JWT Secret 初始化失败，使用配置中的密钥", log.ErrorField(err))
		jwtSecret = k.cfg.Auth.JWTSecret
		if jwtSecret == "" {
			jwtSecret = "media-kernel-default-secret"
		}
	}
	authMiddleware := auth.NewMiddleware(k.authMgr, jwtSecret)
	k.router = router.NewRouter(k.pluginMgr, authMiddleware, k.authMgr, k.mediaHandler, jwtSecret, k.version, k.commit, k.logger)
	k.router.SetupRoutes()

	if k.cfg.MCP.Enabled && k.cfg.MCP.Mode == "sse" && k.mcpServer != nil {
		sseAddr := fmt.Sprintf(":%d", k.cfg.Server.Port+1)
		go func() { k.mcpServer.StartSSEWithAddr(sseAddr) }()
	}
}

func (k *Kernel) Run() error {
	if k.cfg.MCP.Enabled && k.cfg.MCP.Mode == "stdio" {
		go k.startHTTPServer()
		return k.mcpServer.ServeStdio()
	}
	k.startHTTPServer()
	return nil
}

func (k *Kernel) startHTTPServer() {
	addr := k.cfg.Server.Address()
	k.httpSrv = &http.Server{Addr: addr, Handler: k.router, ReadHeaderTimeout: 30 * time.Second}
	k.logger.Info("HTTP 服务器启动", log.String("address", addr))
	if err := k.httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		k.logger.Error("HTTP 服务器异常退出", log.ErrorField(err))
	}
}

func (k *Kernel) Shutdown() {
	k.logger.Info("正在关闭系统...")
	if k.httpSrv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		k.httpSrv.Shutdown(ctx)
	}
	if k.pluginMgr != nil {
		k.pluginMgr.ShutdownAll()
	}
	if k.db != nil {
		sqlDB, _ := k.db.DB()
		sqlDB.Close()
	}
	k.logger.Info("系统已关闭")
}

func (k *Kernel) WaitForSignal() {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
}

func dirFromDSN(dsn string) string {
	for i := len(dsn) - 1; i >= 0; i-- {
		if dsn[i] == '/' {
			return dsn[:i]
		}
	}
	return ""
}
