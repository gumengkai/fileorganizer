package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/gumengkai/fileorganizer/internal/organizer"
	"github.com/spf13/cobra"
)

var (
	bigfileSize    int64   // 最小文件大小 (MB)
	bigfileMove    bool    // 是否移动文件
	bigfileTarget  string  // 目标目录
	bigfileLimit   int     // 限制输出数量
)

var bigfilesCmd = &cobra.Command{
	Use:   "bigfiles <directory>",
	Short: "扫描大文件",
	Long: `扫描指定目录下超过指定大小的文件。

示例:
  # 扫描超过100MB的文件
  fileorganizer bigfiles /home/user --size 100
  
  # 扫描并移动到指定目录
  fileorganizer bigfiles /home/user --size 100 --move --target ~/bigfiles
  
  # 预览模式（不实际移动）
  fileorganizer bigfiles /home/user --size 100 --move --dry-run`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := args[0]
		
		// 转换MB到字节
		minBytes := bigfileSize * 1024 * 1024
		
		// 验证目录
		if _, err := os.Stat(dir); err != nil {
			return fmt.Errorf("目录不存在: %s", dir)
		}
		
		// 如果需要移动，验证目标目录
		if bigfileMove && bigfileTarget != "" {
			if !dryRun {
				if err := os.MkdirAll(bigfileTarget, 0755); err != nil {
					return fmt.Errorf("无法创建目标目录: %v", err)
				}
			}
		}
		
		fmt.Printf("扫描目录: %s\n", dir)
		fmt.Printf("最小大小: %d MB\n", bigfileSize)
		fmt.Println("----------------------------------------")
		
		// 执行扫描
		files, err := organizer.ScanBigFiles(dir, minBytes)
		if err != nil {
			return err
		}
		
		// 限制输出数量
		if bigfileLimit > 0 && len(files) > bigfileLimit {
			files = files[:bigfileLimit]
		}
		
		// 显示结果
		var totalSize int64
		for i, f := range files {
			sizeMB := f.Size / (1024 * 1024)
			fmt.Printf("%d. %s (%d MB)\n", i+1, f.Path, sizeMB)
			totalSize += f.Size
			
			// 移动文件
			if bigfileMove && bigfileTarget != "" {
				targetPath := filepath.Join(bigfileTarget, filepath.Base(f.Path))
				if dryRun {
					fmt.Printf("   [预览] 将移动到: %s\n", targetPath)
				} else {
					if err := organizer.MoveFile(f.Path, targetPath); err != nil {
						fmt.Printf("   [错误] 移动失败: %v\n", err)
					} else {
						fmt.Printf("   [成功] 已移动到: %s\n", targetPath)
					}
				}
			}
		}
		
		fmt.Println("----------------------------------------")
		fmt.Printf("总计: %d 个大文件, 总大小: %d MB\n", len(files), totalSize/(1024*1024))
		
		return nil
	},
}

func init() {
	bigfilesCmd.Flags().Int64VarP(&bigfileSize, "size", "s", 100, "最小文件大小 (MB)")
	bigfilesCmd.Flags().BoolVarP(&bigfileMove, "move", "m", false, "移动文件到目标目录")
	bigfilesCmd.Flags().StringVarP(&bigfileTarget, "target", "t", "", "目标目录路径")
	bigfilesCmd.Flags().IntVarP(&bigfileLimit, "limit", "l", 0, "限制输出数量 (0=全部)")
	bigfilesCmd.Flags().BoolVarP(&dryRun, "dry-run", "d", false, "预览模式，不实际执行")
	bigfilesCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "详细输出")
}