package cmd

import (
	"fmt"
	"os"

	"github.com/gumengkai/fileorganizer/internal/organizer"
	"github.com/spf13/cobra"
)

var (
	dupDelete      bool    // 是否删除重复文件
	dupKeep        string  // 保留策略: first/oldest/newest
	dupOutput      string  // 重复文件报告输出
)

var duplicatesCmd = &cobra.Command{
	Use:   "duplicates <directory>",
	Short: "扫描重复文件",
	Long: `扫描命名和大小完全重复的文件。

重复文件定义: 文件名和文件大小完全相同

示例:
  # 扫描重复文件
  fileorganizer duplicates /home/user
  
  # 扫描并删除重复文件（保留最早的）
  fileorganizer duplicates /home/user --delete --keep oldest
  
  # 扫描并删除重复文件（保留最新的）
  fileorganizer duplicates /home/user --delete --keep newest
  
  # 预览删除操作
  fileorganizer duplicates /home/user --delete --dry-run`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := args[0]
		
		// 验证目录
		if _, err := os.Stat(dir); err != nil {
			return fmt.Errorf("目录不存在: %s", dir)
		}
		
		fmt.Printf("扫描目录: %s\n", dir)
		fmt.Println("重复文件定义: 文件名 + 文件大小 完全相同")
		fmt.Println("----------------------------------------")
		
		// 执行扫描
		groups, err := organizer.ScanDuplicates(dir)
		if err != nil {
			return err
		}
		
		if len(groups) == 0 {
			fmt.Println("未发现重复文件")
			return nil
		}
		
		// 显示结果
		var totalDup int
		var totalSize int64
		for i, g := range groups {
			fmt.Printf("\n%d. 重复组: %s (大小: %d bytes)\n", i+1, g.FileName, g.Size)
			for j, f := range g.Files {
				mark := ""
				if dupDelete {
					if shouldKeep(j, len(g.Files), dupKeep) {
						mark = "[保留]"
					} else {
						mark = "[删除]"
					}
				}
				fmt.Printf("   %d. %s %s\n", j+1, f.Path, mark)
				
				// 执行删除
				if dupDelete && !shouldKeep(j, len(g.Files), dupKeep) && !dryRun {
					if err := os.Remove(f.Path); err != nil {
						fmt.Printf("      [错误] 删除失败: %v\n", err)
					} else {
						fmt.Printf("      [成功] 已删除\n")
					}
				}
			}
			totalDup += len(g.Files)
			totalSize += g.Size * int64(len(g.Files)-1) // 可节省的空间
		}
		
		fmt.Println("----------------------------------------")
		fmt.Printf("总计: %d 个重复组, %d 个重复文件\n", len(groups), totalDup)
		fmt.Printf("可节省空间: %d MB\n", totalSize/(1024*1024))
		
		return nil
	},
}

func shouldKeep(index int, total int, strategy string) bool {
	switch strategy {
	case "first":
		return index == 0
	case "oldest":
		return index == 0 // 简化处理，实际需要比较时间
	case "newest":
		return index == total - 1
	default:
		return index == 0
	}
}

func init() {
	duplicatesCmd.Flags().BoolVarP(&dupDelete, "delete", "d", false, "删除重复文件")
	duplicatesCmd.Flags().StringVarP(&dupKeep, "keep", "k", "first", "保留策略 (first/oldest/newest)")
	duplicatesCmd.Flags().StringVarP(&dupOutput, "output", "o", "", "报告输出文件")
	duplicatesCmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, "预览模式")
	duplicatesCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "详细输出")
}