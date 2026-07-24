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

		state := map[string]interface{}{
			"action":    "config_set",
			"action_id": genActionID(),
			"key":       key,
			"value":     value,
			"status":    "completed",
		}
		writeActionState("config", state)

		if outputJSON {
			data, _ := jsonMarshal(state)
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
