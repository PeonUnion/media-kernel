package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/peon-union/media-kernel/internal/sdk"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// ---------- CLI 配置结构 ----------

// CLIConfig CLI 配置文件结构。
type CLIConfig struct {
	APIURL string `yaml:"api_url"`
	APIKey string `yaml:"api_key,omitempty"`
	Token  string `yaml:"token,omitempty"`
}

// defaultConfigPath 返回默认配置文件路径。
func defaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "./media-cli.yaml"
	}
	return filepath.Join(home, ".config", "media-kernel", "config.yaml")
}

// resolveConfigPath 解析配置文件路径。
func resolveConfigPath() string {
	if cfgFile != "" {
		return cfgFile
	}
	return defaultConfigPath()
}

// loadCLIConfig 加载 CLI 配置文件。
func loadCLIConfig() (*CLIConfig, error) {
	path := resolveConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &CLIConfig{}, nil
		}
		return nil, fmt.Errorf("读取配置文件失败 %s: %w", path, err)
	}

	var cfg CLIConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败 %s: %w", path, err)
	}
	return &cfg, nil
}

// saveCLIConfig 保存 CLI 配置文件。
func saveCLIConfig(cfg *CLIConfig) error {
	path := resolveConfigPath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败 %s: %w", dir, err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("写入配置文件失败 %s: %w", path, err)
	}

	fmt.Printf("✅ 配置已保存到 %s\n", path)
	return nil
}

// ---------- init 命令 ----------

func init() {
	initCmd.Flags().String("username", "admin", "管理员用户名")
	initCmd.Flags().String("password", "", "管理员密码（与 --api-key 二选一）")
	initCmd.Flags().String("api-key", "", "API Key（与 --password 二选一）")
	rootCmd.AddCommand(initCmd)
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "初始化 CLI 配置",
	Long: `初始化 CLI 配置文件，支持两种认证方式：

1. 用户名密码登录（自动获取 Token）：
   media-cli init --endpoint http://localhost:8080 --username admin --password "你的密码"

2. 直接使用 API Key：
   media-cli init --endpoint http://localhost:8080 --api-key "sk-xxx"

配置文件默认存储在 ~/.config/media-kernel/config.yaml，
可通过 --config 指定其他路径。`,
	Example: `  media-cli init --endpoint http://localhost:8080 --password "mypassword"
  media-cli init --endpoint http://localhost:8080 --api-key "sk-xxx"
  media-cli init --config ./my-config.yaml --endpoint http://... --password "xxx"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		endpoint, _ := cmd.Flags().GetString("endpoint")
		if endpoint == "" {
			// 尝试从 --api-url 获取
			endpoint = apiURL
		}
		if endpoint == "" {
			return fmt.Errorf("请指定 --endpoint 或 --api-url")
		}

		password, _ := cmd.Flags().GetString("password")
		apiKeyVal, _ := cmd.Flags().GetString("api-key")

		if password == "" && apiKeyVal == "" {
			return fmt.Errorf("请提供 --password 或 --api-key 之一")
		}

		cfg := &CLIConfig{
			APIURL: endpoint,
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if password != "" {
			// 方式1: 用户名密码登录 → 获取 Token
			username, _ := cmd.Flags().GetString("username")
			client := sdk.NewHTTPClient(endpoint)
			result, err := client.Login(ctx, &sdk.LoginRequest{
				Username: username,
				Password: password,
			})
			if err != nil {
				return fmt.Errorf("登录失败: %w", err)
			}
			cfg.Token = result.Token
			fmt.Printf("✅ 登录成功 [%s]\n", result.Username)
		} else {
			// 方式2: 直接使用 API Key
			cfg.APIKey = apiKeyVal
			fmt.Println("✅ 使用 API Key 认证")
		}

		if err := saveCLIConfig(cfg); err != nil {
			return err
		}
		return nil
	},
}
