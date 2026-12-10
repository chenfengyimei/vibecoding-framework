// Package platform 提供跨平台文件原子写、目录与路径原语，不含业务逻辑。
package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// EnsureDir 创建目录（含父目录），已存在则忽略。
func EnsureDir(path string, perm os.FileMode) error {
	if path == "" {
		return fmt.Errorf("empty dir path")
	}
	return os.MkdirAll(path, perm)
}

// AtomicWrite 以 tmp→fsync→rename 方式写入文件，避免半写状态。
// Windows 上 rename 可能因占用失败，最多重试 3 次。
func AtomicWrite(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := EnsureDir(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".vcf-tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, perm); err != nil {
		return err
	}

	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if err := os.Rename(tmpName, path); err != nil {
			lastErr = err
			if runtime.GOOS == "windows" {
				time.Sleep(50 * time.Millisecond)
				continue
			}
			return err
		}
		return nil
	}
	return fmt.Errorf("atomic rename failed after retries: %w", lastErr)
}

// ReadFileIfExists 读取文件，不存在时返回 (nil, false, nil)。
func ReadFileIfExists(path string) ([]byte, bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

// CleanPath 规范化路径分隔符并清理。
func CleanPath(path string) string {
	return filepath.Clean(path)
}
