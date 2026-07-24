package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/peon-union/media-kernel/internal/sdk"
	"github.com/spf13/cobra"
)

func init() {
	loginCmd.Flags().String("username", "admin", "用户名")
	rootCmd.AddCommand(loginCmd)
}

var loginCmd = &cobra.Command{
	Use:   "login <password>",
	Short: "登录并获取 JWT Token",
	Long: `使用用户名密码登录，获取 JWT Token。
Token 会自动保存在 /tmp/media-kernel/token 文件中供后续命令使用。

示例：
  media-cli login "your-password"
  media-cli login "your-password" --username admin`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		password := args[0]
		username, _ := cmd.Flags().GetString("username")

		client := newSDKClient()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		result, err := client.Login(ctx, &sdk.LoginRequest{
			Username: username,
			Password: password,
		})
		if err != nil {
			return fmt.Errorf("登录失败: %w", err)
		}

		// 保存 token 到文件
		tokenPath := ConfigDir + "/token"
		writeActionState("token", map[string]interface{}{
			"token":    result.Token,
			"username": result.Username,
			"is_admin": result.IsAdmin,
		})
		// 也保存为纯文本方便其他工具使用
		os.WriteFile(tokenPath, []byte(result.Token), 0600)

		if outputJSON {
			data, _ := jsonMarshal(result)
			fmt.Println(string(data))
		} else {
			fmt.Printf("✅ 登录成功 [%s]\n", result.Username)
			fmt.Printf("   Token: %s...\n", result.Token[:min(20, len(result.Token))])
			fmt.Printf("   管理员: %v\n", result.IsAdmin)
		}

		return nil
	},
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
