package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configGetCmd)
	rootCmd.AddCommand(configCmd)
}

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "管理 CLI 配置",
	Long:  `管理 CLI 的持久化配置，如 API URL、Token 等。`,
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "设置配置项",
	Long: `设置 CLI 配置项。

支持的 key:
  api-url    - API 服务地址
  api-key    - API Key
  token      - JWT Token

示例：
  media-cli config set api-url http://localhost:8080
  media-cli config set api-key sk-xxx`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]
		value := args[1]

		// 加载现有配置
		cfg, err := loadCLIConfig()
		if err != nil {
			return fmt.Errorf("加载配置失败: %w", err)
		}

		switch key {
		case "api-url", "api_url", "endpoint":
			cfg.APIURL = value
		case "api-key", "api_key":
			cfg.APIKey = value
		case "token":
			cfg.Token = value
		default:
			return fmt.Errorf("不支持的配置项: %s（支持: api-url, api-key, token）", key)
		}

		if err := saveCLIConfig(cfg); err != nil {
			return err
		}

		if outputJSON {
			data, _ := jsonMarshal(map[string]string{"key": key, "value": value, "status": "ok"})
			fmt.Println(string(data))
		} else {
			fmt.Printf("✅ 已设置 %s = %s\n", key, value)
		}
		return nil
	},
}

var configGetCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "查看配置项",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]

		// 从持久化文件读取
		state, err := readActionState("config")
		if err != nil {
			_ = state // 忽略
		}

		if outputJSON {
			data, _ := jsonMarshal(map[string]string{"key": key})
			fmt.Println(string(data))
		} else {
			fmt.Printf("%s 的当前值未持久化存储（请使用环境变量或 --flag）\n", key)
		}
		return nil
	},
}
