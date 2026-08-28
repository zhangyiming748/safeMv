# safeMv
安全地将多个子文件夹中的文件移动/复制到目标目录（保留目录结构，自动处理同名文件冲突）

## ✨ 功能特性

- 🔍 递归扫描源目录下所有层级的文件
- 📁 按原有目录结构移动/复制到目标目录（保留文件夹结构）
- 🔄 自动处理同名文件冲突，避免覆盖
- 💡 智能重命名：检测到同名文件时自动添加序号 `(1)`, `(2)`...
- 🖥️ 跨平台支持：Windows、Linux、macOS

## 📥 快速下载

| 平台 | 架构 | 下载链接 |
|------|------|----------|
| Linux | amd64 | [safe_linux_amd64](https://github.com/zhangyiming748/safeMv/releases/latest/download/safe_linux_amd64) |
| Linux | arm64 | [safe_linux_arm64](https://github.com/zhangyiming748/safeMv/releases/latest/download/safe_linux_arm64) |
| macOS | amd64 | [safe_darwin_amd64](https://github.com/zhangyiming748/safeMv/releases/latest/download/safe_darwin_amd64) |
| macOS | arm64 | [safe_darwin_arm64](https://github.com/zhangyiming748/safeMv/releases/latest/download/safe_darwin_arm64) |
| Windows | amd64 | [safe_windows_amd64.exe](https://github.com/zhangyiming748/safeMv/releases/latest/download/safe_windows_amd64.exe) |
| Windows | arm64 | [safe_windows_arm64.exe](https://github.com/zhangyiming748/safeMv/releases/latest/download/safe_windows_arm64.exe) |

**一键下载命令：**

```bash
# Linux/macOS
wget https://github.com/zhangyiming748/safeMv/releases/latest/download/safe_$(uname -s | tr '[:upper:]' '[:lower:]')_$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/') -O safe && chmod +x safe

# Windows PowerShell (amd64)
Invoke-WebRequest -Uri "https://github.com/zhangyiming748/safeMv/releases/latest/download/safe_windows_amd64.exe" -OutFile "safe.exe"

# Windows PowerShell (arm64)
Invoke-WebRequest -Uri "https://github.com/zhangyiming748/safeMv/releases/latest/download/safe_windows_arm64.exe" -OutFile "safe.exe"
```

## 📖 使用方法

### 基本语法

```bash
safe mv -r <源目录> -d <目标目录>
```

### 参数说明

| 参数 | 简写 | 说明 | 是否必需 |
|------|------|------|----------|
| `--root` | `-r` | 源文件根目录，将递归扫描此目录下的所有文件 | ✅ 是 |
| `--dst` | `-d` | 目标目录，所有文件将被移动到此目录 | ✅ 是 |

### 全局参数

| 参数 | 简写 | 说明 |
|------|------|------|
| `--version` | `-v` | 显示程序版本 |
| `--help` | `-h` | 显示帮助信息 |

### 使用示例

#### 1. 查看版本信息

```bash
safe -v
# 或
safe --version
```

#### 2. 移动文件（短参数）

```bash
# 将 /home/user/photos 下的所有文件移动到 /backup/photos
safe mv -r /home/user/photos -d /backup/photos
```

#### 3. 移动文件（长参数）

```bash
# Windows 示例
safe mv --root C:\Users\Photos --dst D:\Backup\Photos

# Linux/macOS 示例
safe mv --root ~/Documents/Projects --dst ~/Archive/Projects
```

#### 4. 查看帮助

```bash
# 查看主命令帮助
safe --help

# 查看 mv 子命令帮助
safe mv --help
```

## 🎯 目录结构与同名文件处理机制

工具会在目标目录下重建源目录的子目录结构；当目标位置已存在同名文件时（如重复执行），会自动重命名以避免覆盖：

**示例场景：**
```
源目录结构：
photos/
├── album1/
│   └── image.jpg
├── album2/
│   └── image.jpg
└── image.jpg

执行命令：
safe mv -r photos -d backup

结果（保留目录结构）：
backup/
├── album1/
│   └── image.jpg
├── album2/
│   └── image.jpg
└── image.jpg

若再次执行（目标已存在同名文件），自动重命名：
backup/
├── album1/
│   ├── image.jpg
│   └── image(1).jpg
└── ...
```

## 🔧 从源码构建

如果你希望从源码编译，需要安装 Go 1.26.4 或更高版本：

```bash
# 克隆仓库
git clone https://github.com/zhangyiming748/safeMv.git
cd safeMv

# 安装依赖
go mod download

# 编译
go build -o safe

# Windows 用户
go build -o safe.exe
```

## 📝 注意事项

- ⚠️ 移动操作会改变文件的原始位置，建议先备份重要数据
- 📂 目标目录会被自动创建（如果不存在）
- 🔄 文件移动是原子操作，失败时会跳过该文件并继续处理其他文件
- 📊 移动过程中会在控制台显示每个文件的移动进度