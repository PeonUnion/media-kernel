package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/peon-union/media-kernel/internal/sdk"
	"github.com/spf13/cobra"
)

// ---------- JSON 辅助（避免 import 冲突） ----------

func jsonMarshal(v interface{}) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}

func jsonUnmarshal(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}

// ---------- 构建 SDK 客户端 ----------

func newSDKClient() *sdk.HTTPClient {
	opts := []sdk.ClientOption{}
	if apiKey != "" {
		opts = append(opts, sdk.WithAPIKey(apiKey))
	}
	if token != "" {
		opts = append(opts, sdk.WithToken(token))
	}
	return sdk.NewHTTPClient(apiURL, opts...)
}

// genActionID 生成全局唯一的 action ID。
func genActionID() string {
	return uuid.New().String()[:8]
}

const (
	// ActionDir 存放 action-id 状态文件的目录。
	ActionDir = "/tmp/media-kernel"
	// ConfigDir CLI 配置文件目录。
	ConfigDir = "/tmp/media-kernel"
)

var (
	cfgFile    string
	apiURL     string
	apiKey     string
	token      string
	outputJSON bool
)

// rootCmd 基础命令。
var rootCmd = &cobra.Command{
	Use:   "media-cli",
	Short: "Media Kernel 命令行工具",
	Long: `多媒体资源插件化检索与生成系统的命令行接口。
基于 SDK 封装，支持 action-id 工作流以便 AI Agent 调用。`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// 确保临时目录存在
		return os.MkdirAll(ActionDir, 0755)
	},
}

func init() {
	// 全局持久化标志
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "配置文件路径")
	rootCmd.PersistentFlags().StringVar(&apiURL, "api-url", "http://localhost:8080", "API 服务地址")
	rootCmd.PersistentFlags().StringVar(&apiKey, "api-key", "", "API Key")
	rootCmd.PersistentFlags().StringVar(&token, "token", "", "JWT Token")
	rootCmd.PersistentFlags().BoolVar(&outputJSON, "json", false, "输出 JSON 格式")
}

// Execute 执行根命令。
func Execute() error {
	return rootCmd.Execute()
}

// ---------- 辅助函数 ----------

// writeActionState 将 action 状态写入文件。
func writeActionState(actionID string, state map[string]interface{}) error {
	path := filepath.Join(ActionDir, actionID+".json")
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("创建状态文件失败: %w", err)
	}
	defer f.Close()

	data, err := jsonMarshal(state)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return err
}

// readActionState 读取 action 状态文件。
func readActionState(actionID string) (map[string]interface{}, error) {
	path := filepath.Join(ActionDir, actionID+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取状态文件失败: %w", err)
	}
	var state map[string]interface{}
	if err := jsonUnmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("解析状态文件失败: %w", err)
	}
	return state, nil
}

// clearActionState 清除 action 状态文件。
func clearActionState(actionID string) {
	path := filepath.Join(ActionDir, actionID+".json")
	os.Remove(path)
}

// Ensure imports are used
var _ = fmt.Sprintf
