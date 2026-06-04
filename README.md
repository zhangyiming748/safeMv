# safeMv
安全的使用mv命令移动多个子文件夹可能存在的同名文件到同一个目录

## ✨ 功能特性

- 🔍 递归扫描源目录下所有层级的文件
- 📁 将所有文件平铺移动到目标目录（不保留文件夹结构）
- 🔄 自动处理同名文件冲突，避免覆盖
- 💡 智能重命名：检测到同名文件时自动添加序号 `(1)`, `(2)`...
- 🖥️ 跨平台支持：Windows、Linux、macOS

## 📥 快速下载

| 平台 | 架构 | 下载链接 |
|------|------|----------|
| Linux | amd64 | [smv_linux_amd64](https://github.com/zhangyiming748/safeMv/releases/latest/download/smv_linux_amd64) |
| Linux | arm64 | [smv_linux_arm64](https://github.com/zhangyiming748/safeMv/releases/latest/download/smv_linux_arm64) |
| macOS | amd64 | [smv_darwin_amd64](https://github.com/zhangyiming748/safeMv/releases/latest/download/smv_darwin_amd64) |
| macOS | arm64 | [smv_darwin_arm64](https://github.com/zhangyiming748/safeMv/releases/latest/download/smv_darwin_arm64) |
| Windows | amd64 | [smv_windows_amd64.exe](https://github.com/zhangyiming748/safeMv/releases/latest/download/smv_windows_amd64.exe) |
| Windows | arm64 | [smv_windows_arm64.exe](https://github.com/zhangyiming748/safeMv/releases/latest/download/smv_windows_arm64.exe) |

**一键下载命令：**

```bash
# Linux/macOS
wget https://github.com/zhangyiming748/safeMv/releases/latest/download/smv_$(uname -s | tr '[:upper:]' '[:lower:]')_$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/') -O smv && chmod +x smv

# Windows PowerShell (amd64)
Invoke-WebRequest -Uri "https://github.com/zhangyiming748/safeMv/releases/latest/download/smv_windows_amd64.exe" -OutFile "smv.exe"

# Windows PowerShell (arm64)
Invoke-WebRequest -Uri "https://github.com/zhangyiming748/safeMv/releases/latest/download/smv_windows_arm64.exe" -OutFile "smv.exe"
```

## 📖 使用方法

### 基本语法

```bash
smv file -r <源目录> -d <目标目录>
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
smv -v
# 或
smv --version
```

#### 2. 移动文件（短参数）

```bash
# 将 /home/user/photos 下的所有文件移动到 /backup/photos
smv file -r /home/user/photos -d /backup/photos
```

#### 3. 移动文件（长参数）

```bash
# Windows 示例
smv file --root C:\Users\Photos --dst D:\Backup\Photos

# Linux/macOS 示例
smv file --root ~/Documents/Projects --dst ~/Archive/Projects
```

#### 4. 查看帮助

```bash
# 查看主命令帮助
smv --help

# 查看 file 子命令帮助
smv file --help
```

## 🎯 同名文件处理机制

当不同子目录中存在同名文件时，safeMv 会自动重命名以避免覆盖：

**示例场景：**
```
源目录结构：
photos/
├── album1/
│   └── image.jpg
├── album2/
│   └── image.jpg
└── album3/
    └── image.jpg

执行命令：
smv file -r photos -d backup

结果：
backup/
├── image.jpg       # 第一个文件保持原名
├── image(1).jpg    # 第二个文件自动重命名
└── image(2).jpg    # 第三个文件自动重命名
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
go build -o smv

# Windows 用户
go build -o smv.exe
```

## 📝 注意事项

- ⚠️ 移动操作会改变文件的原始位置，建议先备份重要数据
- 📂 目标目录会被自动创建（如果不存在）
- 🔄 文件移动是原子操作，失败时会跳过该文件并继续处理其他文件
- 📊 移动过程中会在控制台显示每个文件的移动进度