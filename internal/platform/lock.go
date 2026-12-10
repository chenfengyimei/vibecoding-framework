package platform

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// LockInfo 是锁文件内容，用于诊断与陈旧锁判定。
type LockInfo struct {
	PID         int       `json:"pid"`
	Holder      string    `json:"holder"`
	AcquiredAt  time.Time `json:"acquired_at"`
	HeartbeatAt time.Time `json:"heartbeat_at"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// FileLock 是基于 O_CREATE|O_EXCL 的跨平台 advisory 锁。
type FileLock struct {
	path string
	info LockInfo
}

// AcquireLock 在 dir 下获取名为 name 的锁，ttl 为租约时长，timeout 为等待上限。
// 已过期（ExpiresAt 早于当前时间）的锁视为陈旧，移除后重试。
func AcquireLock(dir, name, holder string, ttl, timeout time.Duration) (*FileLock, error) {
	if err := EnsureDir(dir, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, name+".lock")
	deadline := time.Now().Add(timeout)
	for {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			now := time.Now().UTC()
			info := LockInfo{
				PID:         os.Getpid(),
				Holder:      holder,
				AcquiredAt:  now,
				HeartbeatAt: now,
				ExpiresAt:   now.Add(ttl),
			}
			data, _ := json.MarshalIndent(info, "", "  ")
			if _, werr := f.Write(data); werr != nil {
				f.Close()
				os.Remove(path)
				return nil, werr
			}
			if cerr := f.Close(); cerr != nil {
				os.Remove(path)
				return nil, cerr
			}
			return &FileLock{path: path, info: info}, nil
		}
		if !os.IsExist(err) {
			return nil, err
		}
		// 锁已存在：检查是否陈旧。
		if data, rerr := os.ReadFile(path); rerr == nil {
			var existing LockInfo
			if json.Unmarshal(data, &existing) == nil && time.Now().UTC().After(existing.ExpiresAt) {
				_ = os.Remove(path)
				continue
			}
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("lock %s busy (holder may still be active)", name)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// Path 返回锁文件路径。
func (l *FileLock) Path() string { return l.path }

// Info 返回锁信息。
func (l *FileLock) Info() LockInfo { return l.info }

// Release 释放锁（移除锁文件）。
func (l *FileLock) Release() error {
	if l == nil || l.path == "" {
		return nil
	}
	err := os.Remove(l.path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
