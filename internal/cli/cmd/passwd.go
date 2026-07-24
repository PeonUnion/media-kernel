package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/peon-union/media-kernel/internal/sdk"
	"github.com/spf13/cobra"
)

var passwdCmd = &cobra.Command{
	Use:   "passwd",
	Short: "修改登录密码",
	Long: `修改当前登录用户的密码。

需要提供旧密码和新密码。
新密码长度不能少于 8 位。

示例：
  media-cli passwd
  media-cli passwd --old-password "旧密码" --new-password "新密码"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		oldPwd, _ := cmd.Flags().GetString("old-password")
		newPwd, _ := cmd.Flags().GetString("new-password")

		// 交互式输入
		if oldPwd == "" {
			fmt.Print("请输入旧密码: ")
			fmt.Scan(&oldPwd)
		}
		if newPwd == "" {
			fmt.Print("请输入新密码: ")
			fmt.Scan(&newPwd)
		}

		if oldPwd == "" || newPwd == "" {
			return fmt.Errorf("旧密码和新密码不能为空")
		}
		if len(newPwd) < 8 {
			return fmt.Errorf("新密码长度不能少于 8 位")
		}

		client := newSDKClient()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		result, err := client.ChangePassword(ctx, &sdk.ChangePasswordRequest{
			OldPassword: oldPwd,
			NewPassword: newPwd,
		})
		if err != nil {
			return fmt.Errorf("修改密码失败: %w", err)
		}

		if outputJSON {
			data, _ := jsonMarshal(result)
			fmt.Println(string(data))
		} else {
			fmt.Println("✅ " + result.Message)
		}
		return nil
	},
}

func init() {
	passwdCmd.Flags().String("old-password", "", "旧密码")
	passwdCmd.Flags().String("new-password", "", "新密码（不少于 8 位）")
	rootCmd.AddCommand(passwdCmd)
}
