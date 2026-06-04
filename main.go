package main

import (
	"fmt"
	"os"
	"safeMv/core"
	"strings"

	"github.com/spf13/cobra"
)

var (
	// version 通过 ldflags 在编译时注入，格式: -X main.version=v1.0.0
	version = "dev"
	rootDir string
	dstDir  string
	pattern string
)

func main() {
	var rootCmd = &cobra.Command{
		Use:     "smv",
		Short:   "safeMv - 安全移动文件工具",
		Long:    "safeMv 是一个用于安全移动文件的命令行工具",
		Version: version,
	}

	var fileCmd = &cobra.Command{
		Use:   "file",
		Short: "移动文件操作",
		Long:  "将指定根目录下的所有文件移动到目标目录,不保留文件夹结构",
		Run: func(cmd *cobra.Command, args []string) {
			// 处理 pattern 参数：将分号分隔的字符串转换为切片
			var patternList []string
			if pattern != "" {
				// 按分号分割扩展名，并去除空格
				exts := strings.Split(pattern, ";")
				for _, ext := range exts {
					ext = strings.TrimSpace(ext)
					if ext != "" {
						patternList = append(patternList, ext)
					}
				}
			}

			// 如果提供了 pattern 参数，则传入切片；否则传入 nil
			core.SafeMv(rootDir, dstDir, patternList)
			fmt.Printf("文件已从 %s 移动到 %s\n", rootDir, dstDir)
		},
	}

	fileCmd.Flags().StringVarP(&rootDir, "root", "r", "", "源文件根目录")
	fileCmd.Flags().StringVarP(&dstDir, "dst", "d", "", "目标目录")
	fileCmd.Flags().StringVarP(&pattern, "pattern", "p", "", "文件扩展名过滤，多个扩展名用分号分隔，如: mp4;mkv;avi")
	fileCmd.MarkFlagRequired("root")
	fileCmd.MarkFlagRequired("dst")

	rootCmd.AddCommand(fileCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
