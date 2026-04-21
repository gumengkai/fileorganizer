# fileorganizer

一个用 Go 编写的 Linux 文件整理工具，提供大文件扫描、压缩文件处理、重复文件检测等功能。

## 功能特性

| 功能 | 命令 | 说明 |
|------|------|------|
| **大文件扫描** | `bigfiles` | 扫描超过指定大小的文件，支持移动到目标目录 |
| **压缩文件处理** | `unarchive` | 解压所有压缩文件，删除原压缩包 |
| **重复文件扫描** | `duplicates` | 扫描文件名+大小完全相同的文件，支持删除 |
| **疑似重复扫描** | `similar` | 扫描文件名相似但大小不同的文件 |

## 安装

### 从源码编译

```bash
# 克隆仓库
git clone https://github.com/gumengkai/fileorganizer.git
cd fileorganizer

# 编译
go build -o fileorganizer ./cmd/fileorganizer

# 安装到系统
sudo mv fileorganizer /usr/local/bin/
```

### 直接下载

从 [Releases](../../releases) 页面下载预编译的二进制文件。

## 使用指南

### 1. 大文件扫描 (bigfiles)

扫描指定目录下超过指定大小的文件。

```bash
# 扫描超过 100MB 的文件
fileorganizer bigfiles /home/user --size 100

# 扫描超过 500MB 的文件，限制显示前 20 个
fileorganizer bigfiles /home/user --size 500 --limit 20

# 扫描并移动到指定目录
fileorganizer bigfiles /home/user --size 100 --move --target ~/bigfiles

# 预览模式（不实际移动文件）
fileorganizer bigfiles /home/user --size 100 --move --target ~/bigfiles --dry-run
```

**参数说明**：
- `-s, --size` - 最小文件大小（MB），默认 100
- `-m, --move` - 移动文件到目标目录
- `-t, --target` - 目标目录路径
- `-l, --limit` - 限制输出数量（0=全部）
- `-d, --dry-run` - 预览模式，不实际执行
- `-v, --verbose` - 详细输出

### 2. 压缩文件处理 (unarchive)

解压指定目录下的所有压缩文件，并删除原压缩包。

```bash
# 解压并删除压缩包
fileorganizer unarchive /home/user/downloads

# 解压但保留原压缩包
fileorganizer unarchive /home/user/downloads --keep

# 解压到指定目录
fileorganizer unarchive /home/user/downloads --output ~/extracted

# 预览模式
fileorganizer unarchive /home/user/downloads --dry-run
```

**支持的格式**：`.zip`, `.rar`, `.7z`, `.tar`, `.tar.gz`, `.tar.bz2`, `.tgz`, `.gz`

**参数说明**：
- `-k, --keep` - 保留原压缩包（不删除）
- `-o, --output` - 解压输出目录（默认同源目录）
- `-f, --flatten` - 平铺到目标目录（不保留目录结构）
- `-d, --dry-run` - 预览模式
- `-v, --verbose` - 详细输出

### 3. 重复文件扫描 (duplicates)

扫描文件名和文件大小完全相同的重复文件。

```bash
# 扫描重复文件
fileorganizer duplicates /home/user

# 扫描并删除重复文件（保留第一个）
fileorganizer duplicates /home/user --delete --keep first

# 扫描并删除重复文件（保留最早的文件）
fileorganizer duplicates /home/user --delete --keep oldest

# 扫描并删除重复文件（保留最新的文件）
fileorganizer duplicates /home/user --delete --keep newest

# 预览删除操作
fileorganizer duplicates /home/user --delete --dry-run
```

**重复文件定义**：文件名和文件大小完全相同。

**参数说明**：
- `-d, --delete` - 删除重复文件
- `-k, --keep` - 保留策略：`first`（第一个）、`oldest`（最早的）、`newest`（最新的）
- `-o, --output` - 报告输出文件
- `-n, --dry-run` - 预览模式
- `-v, --verbose` - 详细输出

### 4. 疑似重复文件扫描 (similar)

扫描文件名相似但大小不同的疑似重复文件。

```bash
# 扫描疑似重复文件（相似度阈值 80%）
fileorganizer similar /home/user

# 设置相似度阈值（70%）
fileorganizer similar /home/user --threshold 70

# 设置相似度阈值（90%，更严格）
fileorganizer similar /home/user --threshold 90

# 详细输出
fileorganizer similar /home/user --verbose
```

**疑似重复定义**：文件名相似度超过阈值，但文件大小不同。

**参数说明**：
- `-t, --threshold` - 相似度阈值（0-100），默认 80
- `-m, --min-size-diff` - 最小大小差异（字节）
- `-d, --dry-run` - 预览模式
- `-v, --verbose` - 详细输出

## 示例场景

### 清理下载目录

```bash
# 1. 扫描大文件（可能是不必要的）
fileorganizer bigfiles ~/Downloads --size 100

# 2. 解压所有压缩包
fileorganizer unarchive ~/Downloads --keep

# 3. 查找重复文件
fileorganizer duplicates ~/Downloads

# 4. 查找疑似重复文件（可能是同一文件的不同版本）
fileorganizer similar ~/Downloads --threshold 85
```

### 整理项目目录

```bash
# 1. 扫描大文件（可能是编译产物、日志等）
fileorganizer bigfiles ~/projects --size 50 --limit 20

# 2. 解压下载的压缩包
fileorganizer unarchive ~/projects/packages --output ~/projects/extracted

# 3. 查找重复的源代码文件
fileorganizer duplicates ~/projects/src --dry-run
```

### 系统清理

```bash
# 扫描系统大文件
fileorganizer bigfiles /var/log --size 10 --dry-run

# 清理重复的日志文件
fileorganizer duplicates /var/log --delete --keep newest --dry-run
```

## 项目结构

```
fileorganizer/
├── cmd/
│   ├── fileorganizer/
│   │   └── main.go          # CLI 入口
│   ├── root.go              # 根命令定义
│   ├── bigfiles.go          # 大文件扫描命令
│   ├── unarchive.go         # 压缩文件处理命令
│   ├── duplicates.go        # 重复文件扫描命令
│   └── similar.go           # 疑似重复扫描命令
│
├── internal/
│   └── organizer/
│       └── organizer.go     # 核心整理逻辑
│
├── go.mod                   # Go 模块定义
├── go.sum                   # 依赖版本锁定
└── README.md                # 项目文档
```

## 技术栈

- **Go 1.21** - 主要开发语言
- **Cobra** - CLI 框架（github.com/spf13/cobra）
- **系统命令** - 解压依赖系统工具（tar, unzip, 7z, unrar）

## 系统要求

- Linux 平台
- Go 1.21+（用于编译）
- 系统工具：`tar`, `unzip`（标准工具）
- 可选工具：`7z`, `unrar`（用于解压对应格式）

## 性能特点

- **并发扫描** - 使用 filepath.Walk 进行高效目录遍历
- **内存友好** - 流式处理，不缓存大量文件信息
- **排序优化** - 大文件按大小降序排序，快速定位最大文件

## 注意事项

⚠️ **重要提醒**：

1. **删除操作不可恢复** - 使用 `--delete` 前，建议先用 `--dry-run` 预览
2. **压缩文件依赖系统工具** - 需确保系统已安装 tar、unzip 等工具
3. **权限要求** - 某些目录需要 root 权限才能扫描和操作
4. **符号链接** - 当前版本不处理符号链接

## 许可证

MIT License

## 作者

OpenClaw Team

## 相关项目

- [fantok](https://github.com/gumengkai/fantok) - 极简短视频 Android App