package main

import (
	"fmt"
	"os"
	"safeMv/core"

	"github.com/spf13/cobra"
)

var (
	version = "1.0.0"
	rootDir string
	dstDir  string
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
			core.SafeMv(rootDir, dstDir)
			fmt.Printf("文件已从 %s 移动到 %s\n", rootDir, dstDir)
		},
	}

	fileCmd.Flags().StringVarP(&rootDir, "root", "r", "", "源文件根目录")
	fileCmd.Flags().StringVarP(&dstDir, "dst", "d", "", "目标目录")
	fileCmd.MarkFlagRequired("root")
	fileCmd.MarkFlagRequired("dst")

	rootCmd.AddCommand(fileCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
