package cmd

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"
)

func init() {
	downloadCmd.Flags().String("type", "image", "媒体类型 (image/audio/video)")
	downloadCmd.Flags().StringP("output", "o", "", "输出文件路径")
	downloadCmd.MarkFlagRequired("type")
	rootCmd.AddCommand(downloadCmd)
}

var downloadCmd = &cobra.Command{
	Use:   "download <id>",
	Short: "下载资源文件",
	Long: `根据资源 ID 下载媒体文件到本地。

示例：
  media-cli download abc-123 --type image -o ./sunset.jpg
  media-cli download xyz-789 --type video -o ./video.mp4`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileID := args[0]
		mediaType, _ := cmd.Flags().GetString("type")
		outputPath, _ := cmd.Flags().GetString("output")

		downloadURL := fmt.Sprintf("%s/media/%s/%s", apiURL, mediaType, fileID)

		// 自动生成输出文件名
		if outputPath == "" {
			ext := map[string]string{"image": ".jpg", "audio": ".mp3", "video": ".mp4"}
			outputPath = fileID + ext[mediaType]
		}

		actionID := genActionID()
		state := map[string]interface{}{
			"action":     "download",
			"action_id":  actionID,
			"status":     "running",
			"file_id":    fileID,
			"url":        downloadURL,
			"output":     outputPath,
			"started_at": time.Now().UTC().Format(time.RFC3339),
		}
		writeActionState(actionID, state)
		defer clearActionState(actionID)

		// 下载文件
		client := &http.Client{Timeout: 300 * time.Second}
		resp, err := client.Get(downloadURL)
		if err != nil {
			return fmt.Errorf("下载失败: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("下载失败: HTTP %d", resp.StatusCode)
		}

		f, err := os.Create(outputPath)
		if err != nil {
			return fmt.Errorf("创建文件失败: %w", err)
		}
		defer f.Close()

		size, err := io.Copy(f, resp.Body)
		if err != nil {
			return fmt.Errorf("写入文件失败: %w", err)
		}

		state["status"] = "completed"
		state["size"] = size
		state["finished_at"] = time.Now().UTC().Format(time.RFC3339)
		writeActionState(actionID, state)

		if outputJSON {
			data, _ := jsonMarshal(state)
			fmt.Println(string(data))
		} else {
			fmt.Printf("✅ 下载完成 [action: %s]\n", actionID)
			fmt.Printf("   文件: %s (%d 字节)\n", outputPath, size)
		}

		return nil
	},
}
