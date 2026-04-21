package organizer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// FileInfo 文件信息
type FileInfo struct {
	Path    string
	Name    string
	Size    int64
	ModTime string
}

// DuplicateGroup 重复文件组
type DuplicateGroup struct {
	FileName string
	Size     int64
	Files    []FileInfo
}

// SimilarGroup 疑似重复文件组
type SimilarGroup struct {
	BaseName   string
	Similarity int
	Files      []FileInfo
}

// UnarchiveResult 解压结果
type UnarchiveResult struct {
	Source  string
	Output  string
	Success bool
	Error   error
}

// ScanBigFiles 扫描大文件
func ScanBigFiles(dir string, minSize int64) ([]FileInfo, error) {
	var files []FileInfo

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		if info.IsDir() {
			return nil
		}

		if info.Size() >= minSize {
			files = append(files, FileInfo{
				Path:    path,
				Name:    info.Name(),
				Size:    info.Size(),
				ModTime: info.ModTime().Format("2006-01-02"),
			})
		}

		return nil
	})

	// 按大小降序排序
	sortFilesBySize(files)

	return files, err
}

// MoveFile 移动文件
func MoveFile(src, dst string) error {
	dstDir := filepath.Dir(dst)
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return err
	}
	return os.Rename(src, dst)
}

// ScanDuplicates 扫描重复文件（名称+大小相同）
func ScanDuplicates(dir string) ([]DuplicateGroup, error) {
	fileMap := make(map[string][]FileInfo)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		key := fmt.Sprintf("%s_%d", info.Name(), info.Size())
		fileMap[key] = append(fileMap[key], FileInfo{
			Path:    path,
			Name:    info.Name(),
			Size:    info.Size(),
		})

		return nil
	})

	var groups []DuplicateGroup
	for _, files := range fileMap {
		if len(files) > 1 {
			groups = append(groups, DuplicateGroup{
				FileName: files[0].Name,
				Size:     files[0].Size,
				Files:    files,
			})
		}
	}

	return groups, err
}

// ScanSimilarFiles 扫描疑似重复文件（名称相似，大小不同）
func ScanSimilarFiles(dir string, threshold int) ([]SimilarGroup, error) {
	var allFiles []FileInfo

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		allFiles = append(allFiles, FileInfo{
			Path:    path,
			Name:    info.Name(),
			Size:    info.Size(),
		})

		return nil
	})

	groups := findSimilarGroups(allFiles, threshold)
	return groups, err
}

func findSimilarGroups(files []FileInfo, threshold int) []SimilarGroup {
	var groups []SimilarGroup
	used := make(map[int]bool)

	for i := 0; i < len(files); i++ {
		if used[i] {
			continue
		}

		var similarFiles []FileInfo
		similarFiles = append(similarFiles, files[i])
		minSim := 100

		for j := i + 1; j < len(files); j++ {
			if used[j] {
				continue
			}

			sim := calculateSimilarity(files[i].Name, files[j].Name)

			if sim >= threshold && files[i].Size != files[j].Size {
				similarFiles = append(similarFiles, files[j])
				used[j] = true
				if sim < minSim {
					minSim = sim
				}
			}
		}

		if len(similarFiles) > 1 {
			groups = append(groups, SimilarGroup{
				BaseName:   files[i].Name,
				Similarity: minSim,
				Files:      similarFiles,
			})
			used[i] = true
		}
	}

	return groups
}

func calculateSimilarity(name1, name2 string) int {
	base1 := stripExtension(name1)
	base2 := stripExtension(name2)

	if base1 == base2 {
		return 100
	}

	commonPrefix := 0
	minLen := min(len(base1), len(base2))
	for i := 0; i < minLen; i++ {
		if base1[i] == base2[i] {
			commonPrefix++
		} else {
			break
		}
	}

	maxLen := max(len(base1), len(base2))
	if maxLen == 0 {
		return 100
	}

	similarity := (commonPrefix * 100) / maxLen

	if strings.Contains(base1, base2) || strings.Contains(base2, base1) {
		similarity = max(similarity, 80)
	}

	return similarity
}

// UnarchiveAll 解压所有压缩文件
func UnarchiveAll(dir, outputDir string, deleteSource bool, dryRun bool) ([]UnarchiveResult, error) {
	var results []UnarchiveResult
	archiveExts := []string{".zip", ".rar", ".7z", ".tar.gz", ".tar.bz2", ".tgz", ".tar", ".gz"}

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		name := strings.ToLower(info.Name())
		isArchive := false
		for _, ext := range archiveExts {
			if strings.HasSuffix(name, ext) {
				isArchive = true
				break
			}
		}

		if !isArchive {
			return nil
		}

		result := UnarchiveResult{Source: path}

		if dryRun {
			result.Success = true
			result.Output = filepath.Join(outputDir, stripExtension(info.Name()))
			results = append(results, result)
			return nil
		}

		targetDir := filepath.Join(outputDir, stripExtension(info.Name()))
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			result.Error = err
			results = append(results, result)
			return nil
		}

		if err := unarchiveFile(path, targetDir); err != nil {
			result.Error = err
			results = append(results, result)
			return nil
		}

		result.Success = true
		result.Output = targetDir
		results = append(results, result)

		if deleteSource {
			os.Remove(path)
		}

		return nil
	})

	return results, err
}

func unarchiveFile(src, dst string) error {
	name := strings.ToLower(filepath.Base(src))

	if strings.HasSuffix(name, ".tar.gz") || strings.HasSuffix(name, ".tgz") {
		cmd := exec.Command("tar", "-xzf", src, "-C", dst)
		return cmd.Run()
	}

	if strings.HasSuffix(name, ".tar.bz2") {
		cmd := exec.Command("tar", "-xjf", src, "-C", dst)
		return cmd.Run()
	}

	ext := filepath.Ext(src)
	switch ext {
	case ".zip":
		cmd := exec.Command("unzip", "-o", src, "-d", dst)
		return cmd.Run()
	case ".tar":
		cmd := exec.Command("tar", "-xf", src, "-C", dst)
		return cmd.Run()
	case ".7z":
		cmd := exec.Command("7z", "x", src, "-o"+dst, "-y")
		return cmd.Run()
	case ".rar":
		cmd := exec.Command("unrar", "x", "-o+", src, dst+"/")
		return cmd.Run()
	default:
		return fmt.Errorf("unsupported format: %s", ext)
	}
}

func stripExtension(name string) string {
	name = strings.ToLower(name)
	for _, ext := range []string{".tar.gz", ".tar.bz2", ".tgz"} {
		if strings.HasSuffix(name, ext) {
			return name[:len(name)-len(ext)]
		}
	}

	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '.' {
			return name[:i]
		}
	}
	return name
}

func sortFilesBySize(files []FileInfo) {
	for i := 0; i < len(files)-1; i++ {
		for j := i + 1; j < len(files); j++ {
			if files[j].Size > files[i].Size {
				files[i], files[j] = files[j], files[i]
			}
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}