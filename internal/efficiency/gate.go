package efficiency

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/platform"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

// 资源名。SPEC 第十一章要求重型测试与重型构建默认各 1 个槽位。
const (
	ResourceTest  = "test"
	ResourceBuild = "build"
	ResourceAgent = "agent"
)

// Slot 是一个跨进程资源槽位，基于共享锁目录下的编号锁文件。
type Slot struct {
	lock     *platform.FileLock
	Resource string
	Index    int
}

// AcquireSlot 在 slots 个槽位中抢占一个。slots < 1 按 1 处理。
// ttl 必须覆盖操作最长耗时：进程崩溃后槽位靠过期自动回收，而不是永久泄漏。
func AcquireSlot(root, resource string, slots int, holder string, ttl, wait time.Duration) (*Slot, error) {
	if slots < 1 {
		slots = 1
	}
	dir := workspace.LockDir(root)
	deadline := time.Now().Add(wait)
	for {
		for i := 0; i < slots; i++ {
			name := fmt.Sprintf("%s-slot-%d", resource, i)
			lock, err := platform.AcquireLock(dir, name, holder, ttl, 0)
			if err == nil {
				return &Slot{lock: lock, Resource: resource, Index: i}, nil
			}
		}
		if !time.Now().Before(deadline) {
			return nil, fmt.Errorf("resource %s lock busy: all %d slot(s) held", resource, slots)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// Release 归还槽位。
func (s *Slot) Release() error {
	if s == nil {
		return nil
	}
	return s.lock.Release()
}

// BusySlots 返回当前被占用的槽位数，用于诊断与报告。
func BusySlots(root, resource string, slots int) int {
	dir := workspace.LockDir(root)
	busy := 0
	for i := 0; i < slots; i++ {
		name := fmt.Sprintf("%s-slot-%d", resource, i)
		lock, err := platform.AcquireLock(dir, name, "probe", time.Second, 0)
		if err != nil {
			busy++
			continue
		}
		_ = lock.Release()
	}
	return busy
}

// holderKey 把持有者名收敛为安全文件名片段，避免路径穿越。
func holderKey(holder string) string {
	var b strings.Builder
	for _, r := range holder {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "anonymous"
	}
	return b.String()
}

// AcquireHolder 为具名持有者占用一个长期名额（如并行 Agent），活跃数达到 limit 时拒绝。
// 同一持有者重复获取视为续期。计数与获取在同一把闸门锁下完成，避免并发超发。
func AcquireHolder(root, resource string, limit int, holder string, ttl time.Duration) error {
	if limit < 1 {
		limit = 1
	}
	dir := workspace.LockDir(root)
	gate, err := platform.AcquireLock(dir, resource+"-gate", holder, 30*time.Second, 5*time.Second)
	if err != nil {
		return fmt.Errorf("resource %s gate lock busy: %w", resource, err)
	}
	defer gate.Release()

	name := resource + "-holder-" + holderKey(holder)
	active := activeHolders(dir, resource, name)
	if len(active) >= limit {
		return fmt.Errorf("resource %s lock busy: %d/%d holder(s) active (%s)",
			resource, len(active), limit, strings.Join(active, ", "))
	}
	// 名额要一直持有到 ReleaseHolder 或租约过期，因此故意不 Release。
	// 同名重复获取是续期：先移除自己的旧锁，否则 AcquireLock 会把自己判为占用者。
	// 闸门锁保证同一时刻只有一个获取者，移除与重建之间不会被他人插入。
	_ = os.Remove(filepath.Join(dir, name+".lock"))
	if _, err := platform.AcquireLock(dir, name, holder, ttl, 0); err != nil {
		return fmt.Errorf("resource %s lock busy: %w", resource, err)
	}
	return nil
}

// ReleaseHolder 归还具名名额。
func ReleaseHolder(root, resource, holder string) {
	dir := workspace.LockDir(root)
	_ = os.Remove(filepath.Join(dir, resource+"-holder-"+holderKey(holder)+".lock"))
}

// ActiveHolders 返回当前活跃持有者。
func ActiveHolders(root, resource string) []string {
	return activeHolders(workspace.LockDir(root), resource, "")
}

// activeHolders 统计未过期的持有者锁；exclude 用于把自身排除在计数外。
func activeHolders(dir, resource, exclude string) []string {
	prefix := resource + "-holder-"
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []string{}
	}
	out := []string{}
	now := time.Now().UTC()
	for _, e := range entries {
		n := e.Name()
		if !strings.HasPrefix(n, prefix) || !strings.HasSuffix(n, ".lock") {
			continue
		}
		if strings.TrimSuffix(n, ".lock") == exclude {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			continue
		}
		var info platform.LockInfo
		if json.Unmarshal(data, &info) != nil {
			continue
		}
		if now.After(info.ExpiresAt) {
			continue
		}
		out = append(out, info.Holder)
	}
	sort.Strings(out)
	return out
}
