package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/peon-union/media-kernel/internal/sdk"
	"github.com/spf13/cobra"
)

func init() {
	generateCmd.Flags().String("channel", "", "插件渠道名称（必填）")
	generateCmd.Flags().String("media-type", "image", "媒体类型 (image/audio/video)")
	generateCmd.Flags().String("size", "", "生成尺寸（如 1024x1024）")
	generateCmd.Flags().Int("duration", 0, "生成时长（音频/视频，秒）")
	generateCmd.Flags().String("voice", "", "语音类型（音频生成）")

	generateCmd.MarkFlagRequired("channel")
	rootCmd.AddCommand(generateCmd)
}

var generateCmd = &cobra.Command{
	Use:   "generate <prompt>",
	Short: "AI 生成多媒体内容",
	Long: `使用 AI 生成图片、音频或视频内容。

示例：
  media-cli generate "a cute cat" --channel openrouter --media-type image
  media-cli generate "nature sound" --channel openrouter --media-type audio --duration 30 --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		prompt := args[0]
		channel, _ := cmd.Flags().GetString("channel")
		mediaType, _ := cmd.Flags().GetString("media-type")
		size, _ := cmd.Flags().GetString("size")
		duration, _ := cmd.Flags().GetInt("duration")
		voice, _ := cmd.Flags().GetString("voice")

		actionID := genActionID()

		state := map[string]interface{}{
			"action":     "generate",
			"action_id":  actionID,
			"status":     "running",
			"prompt":     prompt,
			"channel":    channel,
			"media_type": mediaType,
			"started_at": time.Now().UTC().Format(time.RFC3339),
		}
		writeActionState(actionID, state)
		defer clearActionState(actionID)

		client := newSDKClient()
		ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
		defer cancel()

		params := map[string]any{}
		if size != "" {
			params["size"] = size
		}
		if duration > 0 {
			params["duration"] = duration
		}
		if voice != "" {
			params["voice"] = voice
		}

		result, err := client.Generate(ctx, &sdk.GenerateRequest{
			Channel:   channel,
			MediaType: mediaType,
			Prompt:    prompt,
			Params:    params,
		})
		if err != nil {
			state["status"] = "failed"
			state["error"] = err.Error()
			state["finished_at"] = time.Now().UTC().Format(time.RFC3339)
			writeActionState(actionID, state)
			return fmt.Errorf("生成失败: %w", err)
		}

		state["status"] = "completed"
		state["count"] = len(result.Items)
		state["finished_at"] = time.Now().UTC().Format(time.RFC3339)
		writeActionState(actionID, state)

		if outputJSON {
			output := map[string]interface{}{
				"action_id": actionID,
				"result":    result,
			}
			data, _ := jsonMarshal(output)
			fmt.Println(string(data))
		} else {
			fmt.Printf("✅ 生成完成 [action: %s]\n", actionID)
			for i, item := range result.Items {
				url := sdk.GetFileURL(item.FileRef.ID, item.FileRef.Type)
				fmt.Printf("\n  [%d] %s\n", i+1, item.Title)
				fmt.Printf("      类型: %s\n", item.FileRef.Type)
				fmt.Printf("      访问: %s\n", url)
			}
			fmt.Println()
		}

		return nil
	},
}
