package config

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

// Config 系统顶层配置结构。
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	MCP      MCPConfig      `mapstructure:"mcp"`
	Storage  StorageConfig  `mapstructure:"storage"`
	Auth     AuthConfig     `mapstructure:"auth"`
	Plugins  PluginsConfig  `mapstructure:"plugins"`
	Log      LogConfig      `mapstructure:"log"`
}

// ServerConfig HTTP 服务器配置。
type ServerConfig struct {
	Port int `mapstructure:"port"`
}

// Address 返回监听地址字符串。
func (s ServerConfig) Address() string {
	return fmt.Sprintf(":%d", s.Port)
}

// DatabaseConfig 数据库连接配置。
type DatabaseConfig struct {
	Driver       string `mapstructure:"driver"`
	DSN          string `mapstructure:"dsn"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
}

// MCPConfig Model Context Protocol 配置。
type MCPConfig struct {
	Enabled        bool   `mapstructure:"enabled"`
	Mode           string `mapstructure:"mode"` // "stdio" 或 "sse"
	HTTPPath       string `mapstructure:"http_path"`
	APIKeyRequired bool   `mapstructure:"api_key_required"`
}

// StorageConfig 文件存储配置（插件不可知，由系统统一管理）。
type StorageConfig struct {
	Type            string    `mapstructure:"type"` // "local" 或 "s3"
	LocalPath       string    `mapstructure:"local_path"`
	AccessURLExpiry int       `mapstructure:"access_url_expiry"` // 访问 URL 有效期（秒）
	SecretKey       string    `mapstructure:"secret_key"`        // 可选，用于签名
	S3              *S3Config `mapstructure:"s3,omitempty"`
}

// S3Config S3 存储配置。
type S3Config struct {
	Endpoint      string `mapstructure:"endpoint"`
	Region        string `mapstructure:"region"`
	Bucket        string `mapstructure:"bucket"`
	AccessKey     string `mapstructure:"access_key"`
	SecretKey     string `mapstructure:"secret_key"`
	PresignExpiry int    `mapstructure:"presign_expiry"`
}

// AuthConfig 认证配置。
type AuthConfig struct {
	JWTSecret    string `mapstructure:"jwt_secret"`
	APIKeyHeader string `mapstructure:"api_key_header"`
}

// PluginsConfig 插件配置。
type PluginsConfig struct {
	Dir             string   `mapstructure:"dir"`
	ConfigsDir      string   `mapstructure:"configs_dir"`
	DisabledPlugins []string `mapstructure:"disabled"` // 禁用的插件名称列表
}

// IsPluginDisabled 判断指定插件是否被禁用。
func (p PluginsConfig) IsPluginDisabled(name string) bool {
	for _, d := range p.DisabledPlugins {
		if d == name {
			return true
		}
	}
	return false
}

// LogConfig 日志配置。
type LogConfig struct {
	Level       string   `mapstructure:"level"`
	OutputPaths []string `mapstructure:"output_paths"`
}

// Load 加载配置。dataDir 为运行数据目录，为空时使用当前目录。
// 配置查找顺序: <dataDir>/config/config.yaml → ./config.yaml → 默认值
func Load(dataDir string) (*Config, error) {
	v := viper.New()

	v.SetConfigName("config")
	v.SetConfigType("yaml")

	// 搜索路径：data-dir 优先
	if dataDir != "" {
		v.AddConfigPath(filepath.Join(dataDir, "config"))
	}
	v.AddConfigPath(".")
	v.AddConfigPath("./config")

	// 支持环境变量覆盖
	v.SetEnvPrefix("MEDIA_KERNEL")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// 设置默认值（含 dataDir 路径模板）
	setDefaults(v, dataDir)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("读取配置文件失败: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}

	// 若 dataDir 指定，将相对路径解析为绝对路径
	if dataDir != "" {
		resolvePaths(&cfg, dataDir)
	}

	if err := validate(&cfg); err != nil {
		return nil, fmt.Errorf("配置校验失败: %w", err)
	}

	return &cfg, nil
}

// resolvePaths 将配置中的相对路径基于 dataDir 解析。
func resolvePaths(cfg *Config, dataDir string) {
	if !filepath.IsAbs(cfg.Database.DSN) {
		cfg.Database.DSN = filepath.Join(dataDir, "db", filepath.Base(cfg.Database.DSN))
	}
	if !filepath.IsAbs(cfg.Storage.LocalPath) {
		cfg.Storage.LocalPath = filepath.Join(dataDir, "storage")
	}
	if !filepath.IsAbs(cfg.Plugins.Dir) {
		cfg.Plugins.Dir = filepath.Join(dataDir, "plugins")
	}
	if !filepath.IsAbs(cfg.Plugins.ConfigsDir) {
		cfg.Plugins.ConfigsDir = filepath.Join(dataDir, "config", "plugins")
	}
	resolved := make([]string, 0, len(cfg.Log.OutputPaths))
	for _, p := range cfg.Log.OutputPaths {
		if p == "stdout" || p == "stderr" || filepath.IsAbs(p) {
			resolved = append(resolved, p)
		} else {
			resolved = append(resolved, filepath.Join(dataDir, "logs", filepath.Base(p)))
		}
	}
	cfg.Log.OutputPaths = resolved
}

// setDefaults 设置合理的默认值，含 dataDir 感知。

// setDefaults 设置合理的默认值，含 dataDir 感知。
func setDefaults(v *viper.Viper, dataDir string) {
	v.SetDefault("server.port", 8080)

	v.SetDefault("database.driver", "sqlite")
	v.SetDefault("database.dsn", "./data/media.db")
	v.SetDefault("database.max_open_conns", 10)
	v.SetDefault("database.max_idle_conns", 5)

	v.SetDefault("database.driver", "sqlite")
	v.SetDefault("database.dsn", "./data/media.db")
	v.SetDefault("database.max_open_conns", 10)
	v.SetDefault("database.max_idle_conns", 5)

	v.SetDefault("mcp.enabled", false)
	v.SetDefault("mcp.mode", "sse")
	v.SetDefault("mcp.http_path", "/sse")
	v.SetDefault("mcp.api_key_required", false)

	v.SetDefault("storage.type", "local")
	v.SetDefault("storage.local_path", "./storage")
	v.SetDefault("storage.access_url_expiry", 3600)

	v.SetDefault("auth.api_key_header", "X-API-Key")

	v.SetDefault("plugins.dir", "./plugins")
	v.SetDefault("plugins.configs_dir", "./configs")

	v.SetDefault("log.level", "info")
	v.SetDefault("log.output_paths", []string{"stdout"})
}

// validate 校验配置合法性。
func validate(cfg *Config) error {
	if cfg.Database.Driver != "sqlite" {
		return fmt.Errorf("首版仅支持 sqlite 驱动，当前: %s", cfg.Database.Driver)
	}

	if cfg.MCP.Enabled {
		if cfg.MCP.Mode != "stdio" && cfg.MCP.Mode != "sse" {
			return fmt.Errorf("MCP 模式仅支持 stdio 或 sse，当前: %s", cfg.MCP.Mode)
		}
	}

	if cfg.Storage.Type != "local" && cfg.Storage.Type != "s3" {
		return fmt.Errorf("存储类型仅支持 local 或 s3，当前: %s", cfg.Storage.Type)
	}

	return nil
}
