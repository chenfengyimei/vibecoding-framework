package efficiency

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

// SPEC §11 的重型测试/构建上限必须跨进程生效：槽位占满时后来者拿不到。
func TestSlotExhaustionBlocksSecondHolder(t *testing.T) {
	root := tempProject(t)
	first, err := AcquireSlot(root, ResourceTest, 1, "a", time.Minute, 0)
	if err != nil {
		t.Fatalf("first slot: %v", err)
	}
	if _, err := AcquireSlot(root, ResourceTest, 1, "b", time.Minute, 0); err == nil {
		t.Fatal("单槽位被两个持有者同时占用")
	} else if !strings.Contains(err.Error(), "lock busy") {
		t.Fatalf("错误未标记锁占用（退出码 8 依赖它）: %v", err)
	}
	if busy := BusySlots(root, ResourceTest, 1); busy != 1 {
		t.Fatalf("busy=%d", busy)
	}
	if err := first.Release(); err != nil {
		t.Fatal(err)
	}
	second, err := AcquireSlot(root, ResourceTest, 1, "b", time.Minute, 0)
	if err != nil {
		t.Fatalf("释放后仍拿不到槽位: %v", err)
	}
	_ = second.Release()
}

func TestMultipleSlotsAllowParallelUpToLimit(t *testing.T) {
	root := tempProject(t)
	a, err := AcquireSlot(root, ResourceBuild, 2, "a", time.Minute, 0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := AcquireSlot(root, ResourceBuild, 2, "b", time.Minute, 0)
	if err != nil {
		t.Fatalf("两个槽位应允许两个持有者: %v", err)
	}
	if _, err := AcquireSlot(root, ResourceBuild, 2, "c", time.Minute, 0); err == nil {
		t.Fatal("超出槽位上限仍被放行")
	}
	_ = a.Release()
	_ = b.Release()
}

// 进程崩溃后槽位靠 TTL 过期回收，不能永久泄漏。
func TestExpiredSlotIsReclaimed(t *testing.T) {
	root := tempProject(t)
	if _, err := AcquireSlot(root, ResourceTest, 1, "crashed", time.Millisecond, 0); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	s, err := AcquireSlot(root, ResourceTest, 1, "next", time.Minute, 0)
	if err != nil {
		t.Fatalf("过期槽位未被回收: %v", err)
	}
	_ = s.Release()
}

func TestHolderLimitEnforced(t *testing.T) {
	root := tempProject(t)
	if err := AcquireHolder(root, ResourceAgent, 2, "codex", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := AcquireHolder(root, ResourceAgent, 2, "dsh", time.Minute); err != nil {
		t.Fatal(err)
	}
	err := AcquireHolder(root, ResourceAgent, 2, "third", time.Minute)
	if err == nil {
		t.Fatal("agents.max_parallel=2 时第三个 Agent 仍被放行")
	}
	if !strings.Contains(err.Error(), "lock busy") {
		t.Fatalf("错误未标记锁占用: %v", err)
	}
	if got := ActiveHolders(root, ResourceAgent); len(got) != 2 {
		t.Fatalf("active=%v", got)
	}
	ReleaseHolder(root, ResourceAgent, "codex")
	if err := AcquireHolder(root, ResourceAgent, 2, "third", time.Minute); err != nil {
		t.Fatalf("释放名额后仍被拒绝: %v", err)
	}
}

// 同一持有者重复 claim 是续期，不得把自己算成额外占用。
func TestSameHolderReacquireIsRenewal(t *testing.T) {
	root := tempProject(t)
	for i := 0; i < 3; i++ {
		if err := AcquireHolder(root, ResourceAgent, 1, "codex", time.Minute); err != nil {
			t.Fatalf("第 %d 次续期失败: %v", i+1, err)
		}
	}
	if got := ActiveHolders(root, ResourceAgent); len(got) != 1 {
		t.Fatalf("active=%v", got)
	}
}

func TestExpiredHolderDoesNotConsumeQuota(t *testing.T) {
	root := tempProject(t)
	if err := AcquireHolder(root, ResourceAgent, 1, "stale", time.Millisecond); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	if err := AcquireHolder(root, ResourceAgent, 1, "fresh", time.Minute); err != nil {
		t.Fatalf("过期持有者仍占用名额: %v", err)
	}
}

// 持有者名来自外部输入，锁文件必须留在锁目录内，不能穿越。
func TestHolderNameCannotEscapeLockDir(t *testing.T) {
	root := tempProject(t)
	if err := AcquireHolder(root, ResourceAgent, 4, "../../evil", time.Minute); err != nil {
		t.Fatal(err)
	}
	dir := workspace.LockDir(root)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range entries {
		if strings.Contains(e.Name(), "evil") {
			found = true
		}
		if strings.ContainsAny(e.Name(), "/\\") {
			t.Fatalf("锁文件名含分隔符: %q", e.Name())
		}
	}
	if !found {
		t.Fatal("持有者锁未创建在锁目录内")
	}
	for _, outside := range []string{"evil.lock", filepath.Join(filepath.Dir(dir), "evil.lock")} {
		if _, err := os.Stat(outside); err == nil {
			t.Fatalf("锁文件逃逸到 %s", outside)
		}
	}
	if got := holderKey("../../evil"); strings.ContainsAny(got, "/\\") {
		t.Fatalf("holderKey 未过滤分隔符: %q", got)
	}
	name := ResourceAgent + "-holder-" + holderKey("../../evil") + ".lock"
	if filepath.Base(name) != name {
		t.Fatalf("组合后的锁名不是单一路径成分: %q", name)
	}
	if holderKey("") == "" {
		t.Fatal("空持有者名产生空文件名")
	}
}
