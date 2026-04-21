package cmd

import (
	"fmt"
	"os"

	"github.com/gumengkai/fileorganizer/internal/organizer"
	"github.com/spf13/cobra"
)

var (
	unarchiveDelete    bool    // 解压后删除原文件
	unarchiveFlatten    bool    // 平铺到目标目录
	unarchiveOutput     string  // 解压输出目录
)

var unarchiveCmd = &cobra.Command{
	Use:   "unarchive <directory>",
	Short: "解压压缩文件",
	Long: `解压指定目录下的所有压缩文件，并删除原压缩包。

支持的格式: .zip, .rar, .tar, .gz, .bz2, .7z, .xz

示例:
  # 解压并删除压缩包
  fileorganizer unarchive /home/user/downloads
  
  # 解压但不删除压缩包
  fileorganizer unarchive /home/user/downloads --keep
  
  # 解压到指定目录
  fileorganizer unarchive /home/user/downloads --output ~/extracted
  
  # 预览模式
  fileorganizer unarchive /home/user/downloads --dry-run`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := args[0]
		
		// 验证目录
		if _, err := os.Stat(dir); err != nil {
			return fmt.Errorf("目录不存在: %s", dir)
		}
		
		// 设置输出目录
		outputDir := unarchiveOutput
		if outputDir == "" {
			outputDir = dir
		}
		
		fmt.Printf("扫描目录: %s\n", dir)
		fmt.Printf("输出目录: %s\n", outputDir)
		fmt.Printf("删除原文件: %v\n", !unarchiveDelete)
		fmt.Println("----------------------------------------")
		
		// 执行解压
		results, err := organizer.UnarchiveAll(dir, outputDir, !unarchiveDelete, dryRun)
		if err != nil {
			return err
		}
		
		// 显示结果
		var successCount, failCount int
		for _, r := range results {
			if r.Success {
				successCount++
				fmt.Printf("[成功] %s -> %s\n", r.Source, r.Output)
				if !unarchiveDelete && !dryRun {
					fmt.Printf("        已删除原文件\n")
				}
			} else {
				failCount++
				fmt.Printf("[失败] %s: %v\n", r.Source, r.Error)
			}
		}
		
		fmt.Println("----------------------------------------")
		fmt.Printf("总计: %d 成功, %d 失败\n", successCount, failCount)
		
		return nil
	},
}

func init() {
	unarchiveCmd.Flags().BoolVarP(&unarchiveDelete, "keep", "k", false, "保留原压缩包（不删除）")
	unarchiveCmd.Flags().StringVarP(&unarchiveOutput, "output", "o", "", "解压输出目录")
	unarchiveCmd.Flags().BoolVarP(&unarchiveFlatten, "flatten", "f", false, "平铺到目标目录（不保留目录结构）")
	unarchiveCmd.Flags().BoolVarP(&dryRun, "dry-run", "d", false, "预览模式")
	unarchiveCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "详细输出")
}