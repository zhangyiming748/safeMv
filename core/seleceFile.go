package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/zhangyiming748/finder"
)

// getUniqueFilePath 获取不冲突的文件路径，如果目标文件已存在则添加序号
func getUniqueFilePath(dstDir, fileName string) string {
	targetPath := filepath.Join(dstDir, fileName)

	// 如果文件不存在，直接返回
	if _, err := os.Stat(targetPath); os.IsNotExist(err) {
		return targetPath
	}

	// 文件已存在，需要重命名
	// 分离文件名和扩展名
	ext := filepath.Ext(fileName)
	nameWithoutExt := strings.TrimSuffix(fileName, ext)

	// 尝试添加序号 (1), (2), (3)...
	counter := 1
	for {
		newFileName := fmt.Sprintf("%s(%d)%s", nameWithoutExt, counter, ext)
		newPath := filepath.Join(dstDir, newFileName)

		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			return newPath
		}
		counter++
	}
}

func SafeMv(root, dst string, pattern []string) {
	fps := finder.FindAllFiles(root)

	// 确保目标目录存在
	if err := os.MkdirAll(dst, os.ModePerm); err != nil {
		fmt.Printf("创建目标目录失败: %v\n", err)
		return
	}

	// 移动所有文件到目标目录
	for _, filePath := range fps {
		// 如果指定了文件模式过滤，则只处理匹配的文件
		if pattern != nil {
			// 检查当前文件路径是否在允许的 pattern 列表中
			// 如果不在列表中，跳过该文件，继续处理下一个
			ext := filepath.Ext(filePath)
			ext = strings.Replace(ext, ".", "", -1)
			if !inSlice(ext, pattern) {
				continue
			}
		}
		fileName := filepath.Base(filePath)

		// 获取不冲突的目标路径
		targetPath := getUniqueFilePath(dst, fileName)

		// 移动文件
		if err := os.Rename(filePath, targetPath); err != nil {
			fmt.Printf("移动文件失败 [%s -> %s]: %v\n", filePath, targetPath, err)
			continue
		}

		fmt.Printf("已移动: %s -> %s\n", filePath, targetPath)
	}
}

func inSlice(key string, pattern []string) bool {
	// 判断key是否在pattern切片中
	for _, v := range pattern {
		if v == key {
			return true
		}
	}
	return false
}
