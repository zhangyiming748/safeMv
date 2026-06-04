# safeMv
安全的使用mv命令移动多个子文件夹可能存在的同名文件到同一个目录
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

# Windows PowerShell
Invoke-WebRequest -Uri "https://github.com/zhangyiming748/safeMv/releases/latest/download/smv_windows_amd64.exe" -OutFile "smv.exe"
Invoke-WebRequest -Uri "https://github.com/zhangyiming748/safeMv/releases/latest/download/smv_windows_armd64.exe" -OutFile "smv.exe"
```