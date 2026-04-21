package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "fileorganizer",
	Short: "文件整理工具 - 扫描、整理、优化文件",
	Long: `文件整理工具用于Linux平台，提供以下功能：
  
  1. 大文件扫描 - 扫描超过指定大小的文件
  2. 压缩文件处理 - 解压并删除压缩包
  3. 重复文件扫描 - 扫描命名和大小完全重复的文件
  4. 疑似重复文件扫描 - 扫描命名相似但大小不同的文件`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(bigfilesCmd)
	rootCmd.AddCommand(unarchiveCmd)
	rootCmd.AddCommand(duplicatesCmd)
	rootCmd.AddCommand(similarCmd)
}

// 全局选项
var (
	dryRun    bool
	verbose   bool
	outputDir string
)