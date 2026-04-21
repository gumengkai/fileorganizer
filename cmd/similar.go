package cmd

import (
	"fmt"
	"os"

	"github.com/gumengkai/fileorganizer/internal/organizer"
	"github.com/spf13/cobra"
)

var (
	similarThreshold   int     // 相似度阈值 (0-100)
	similarMinSizeDiff  int64   // 最小大小差异 (字节)
	similarDelete       bool    // 是否删除疑似重复
)

var similarCmd = &cobra.Command{
	Use:   "similar <directory>",
	Short: "扫描疑似重复文件",
	Long: `扫描命名相似但大小不同的文件。

疑似重复定义: 文件名相似度超过阈值，但文件大小不同

示例:
  # 扫描疑似重复文件
  fileorganizer similar /home/user
  
  # 设置相似度阈值 (默认80)
  fileorganizer similar /home/user --threshold 70
  
  # 扫描并列出详细信息
  fileorganizer similar /home/user --verbose`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := args[0]
		
		// 验证目录
		if _, err := os.Stat(dir); err != nil {
			return fmt.Errorf("目录不存在: %s", dir)
		}
		
		fmt.Printf("扫描目录: %s\n", dir)
		fmt.Printf("相似度阈值: %d%%\n", similarThreshold)
		fmt.Println("疑似重复定义: 文件名相似 + 文件大小不同")
		fmt.Println("----------------------------------------")
		
		// 执行扫描
		groups, err := organizer.ScanSimilarFiles(dir, similarThreshold)
		if err != nil {
			return err
		}
		
		if len(groups) == 0 {
			fmt.Println("未发现疑似重复文件")
			return nil
		}
		
		// 显示结果
		for i, g := range groups {
			fmt.Printf("\n%d. 疑似重复组 (相似度: %d%%):\n", i+1, g.Similarity)
			for j, f := range g.Files {
				sizeKB := f.Size / 1024
				fmt.Printf("   %d. %s (%d KB)\n", j+1, f.Path, sizeKB)
			}
		}
		
		fmt.Println("----------------------------------------")
		fmt.Printf("总计: %d 个疑似重复组\n", len(groups))
		
		return nil
	},
}

func init() {
	similarCmd.Flags().IntVarP(&similarThreshold, "threshold", "t", 80, "相似度阈值 (0-100)")
	similarCmd.Flags().Int64VarP(&similarMinSizeDiff, "min-size-diff", "m", 0, "最小大小差异 (字节)")
	similarCmd.Flags().BoolVarP(&dryRun, "dry-run", "d", false, "预览模式")
	similarCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "详细输出")
}