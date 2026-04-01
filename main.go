package main

import (
	"archive/tar"
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const (
	batchSize     = 50        // 每批打包的文件数量，可根据实际调整（30~100 都合理）
	tarBufferSize = 64 * 1024 // tar 写入缓冲区大小：64KB，平衡速度与内存
)

func main() {
	srcDir := "/mnt/c/Users/70236/Desktop" // ← 修改为你的照片/视频源目录
	dstDir := `/mnt/d/KuGou`               // ← 修改为 U 盘目标目录

	// 确保目标目录存在
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		fmt.Printf("创建目标目录失败: %v\n", err)
		return
	}

	var batch []string
	batchNum := 0

	err := filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			fmt.Printf("访问路径错误 %s: %v\n", path, err)
			return err
		}
		if info.IsDir() {
			return nil
		}

		// 只处理常见图片和视频格式（可自行扩展）
		// ext := strings.ToLower(filepath.Ext(path))
		// if !strings.Contains(".jpg.jpeg.png.gif.bmp.mp4.mov.avi.mkv", ext) {
		// return nil
		// }

		batch = append(batch, path)

		if len(batch) >= batchSize {
			batchNum++
			tarName := filepath.Join(dstDir, fmt.Sprintf("batch_%03d.tar", batchNum))
			if err := createTarBatch(batch, tarName, srcDir); err != nil {
				fmt.Printf("打包失败 %s: %v\n", tarName, err)
			} else {
				fmt.Printf("✓ 已完成第 %d 批: %s (%d 个文件)\n", batchNum, tarName, len(batch))
			}
			batch = batch[:0] // 清空当前批次，释放内存
		}
		return nil
	})

	// 处理最后剩余的文件
	if len(batch) > 0 {
		batchNum++
		tarName := filepath.Join(dstDir, fmt.Sprintf("batch_%03d.tar", batchNum))
		if err := createTarBatch(batch, tarName, srcDir); err != nil {
			fmt.Printf("最后一批打包失败: %v\n", err)
		} else {
			fmt.Printf("✓ 已完成最后一批: %s (%d 个文件)\n", tarName, len(batch))
		}
	}

	if err != nil {
		fmt.Println("遍历过程中发生错误:", err)
	} else {
		fmt.Printf("\n全部完成！共生成 %d 个 tar 文件。\n", batchNum)
	}
}

// createTarBatch 创建一个 tar 文件，使用 bufio 缓冲写入以降低内存压力和 syscall 次数
func createTarBatch(files []string, tarPath string, srcDir string) error {
	tarFile, err := os.Create(tarPath)
	if err != nil {
		return err
	}
	defer tarFile.Close()

	// 使用 bufio.Writer 包装，减少底层写入次数
	bufWriter := bufio.NewWriterSize(tarFile, tarBufferSize)
	defer bufWriter.Flush() // 确保所有数据写入磁盘

	tw := tar.NewWriter(bufWriter)
	defer tw.Close()

	for _, file := range files {
		if err := addFileToTar(tw, file, srcDir); err != nil {
			return fmt.Errorf("添加文件 %s 失败: %w", file, err)
		}
	}

	// 显式 Flush 确保缓冲区内容全部写入
	return bufWriter.Flush()
}

// addFileToTar 把单个文件流式添加到 tar 中（不把整个文件加载到内存）
func addFileToTar(tw *tar.Writer, filePath string, srcDir string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return err
	}

	// 使用相对路径，解压后保持目录结构
	relPath, err := filepath.Rel(srcDir, filePath)
	if err != nil {
		relPath = filepath.Base(filePath) // 降级处理
	}

	header, err := tar.FileInfoHeader(info, "")
	if err != nil {
		return err
	}
	header.Name = filepath.ToSlash(relPath) // 使用 / 作为分隔符，跨平台兼容

	if err := tw.WriteHeader(header); err != nil {
		return err
	}

	// io.Copy 是流式的，内存占用固定（内部 ~32KB 缓冲）
	_, err = io.Copy(tw, f)
	return err
}
