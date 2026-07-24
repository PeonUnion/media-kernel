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
	searchCmd.Flags().String("channel", "", "插件渠道名称（必填）")
	searchCmd.Flags().String("media-type", "image", "媒体类型 (image/audio/video)")
	searchCmd.Flags().Int("page", 1, "页码")
	searchCmd.Flags().Int("limit", 20, "每页数量")

	searchCmd.MarkFlagRequired("channel")
	rootCmd.AddCommand(searchCmd)
}

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "搜索多媒体资源",
	Long: `根据关键词搜索多媒体资源，支持图片、音频、视频。

基于 action-id 工作流：每次搜索生成唯一 ID，
状态文件存放于 /tmp/media-kernel/{action-id}.json，
搜索完成后自动清除。

示例：
  media-cli search sunset --channel pixabay --media-type image
  media-cli search "cat video" --channel pixabay --media-type video --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]
		channel, _ := cmd.Flags().GetString("channel")
		mediaType, _ := cmd.Flags().GetString("media-type")
		page, _ := cmd.Flags().GetInt("page")
		limit, _ := cmd.Flags().GetInt("limit")

		// 生成 action ID
		actionID := genActionID()

		// 记录开始状态
		state := map[string]interface{}{
			"action":     "search",
			"action_id":  actionID,
			"status":     "running",
			"query":      query,
			"channel":    channel,
			"media_type": mediaType,
			"started_at": time.Now().UTC().Format(time.RFC3339),
		}
		writeActionState(actionID, state)

		// 执行搜索
		client := newSDKClient()
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		result, err := client.Search(ctx, &sdk.SearchRequest{
			Channel:   channel,
			MediaType: mediaType,
			Query:     query,
			Page:      page,
			PerPage:   limit,
		})

		// 清除状态文件（无论成功或失败）
		defer clearActionState(actionID)

		if err != nil {
			state["status"] = "failed"
			state["error"] = err.Error()
			state["finished_at"] = time.Now().UTC().Format(time.RFC3339)
			writeActionState(actionID, state)
			return fmt.Errorf("搜索失败: %w", err)
		}

		// 更新完成状态
		state["status"] = "completed"
		state["total"] = result.Total
		state["count"] = len(result.Items)
		state["finished_at"] = time.Now().UTC().Format(time.RFC3339)
		writeActionState(actionID, state)

		// 输出
		if outputJSON {
			output := map[string]interface{}{
				"action_id": actionID,
				"result":    result,
			}
			data, _ := jsonMarshal(output)
			fmt.Println(string(data))
		} else {
			fmt.Printf("✅ 搜索完成 [action: %s]\n", actionID)
			fmt.Printf("   共 %d 个结果，当前显示 %d 个\n", result.Total, len(result.Items))
			for i, item := range result.Items {
				url := sdk.GetFileURL(item.FileRef.ID, item.FileRef.Type)
				fmt.Printf("\n  [%d] %s\n", i+1, item.Title)
				fmt.Printf("      类型: %s\n", item.FileRef.Type)
				fmt.Printf("      访问: %s\n", url)
				if item.SourceID != "" {
					fmt.Printf("      来源ID: %s\n", item.SourceID)
				}
			}
			fmt.Println()
		}

		return nil
	},
}

// Ensure os is used
var _ = os.Args
