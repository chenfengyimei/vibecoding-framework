package task

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/persistence"
	"github.com/chenfengyimei/vibecoding-framework/internal/platform"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

func lockDir(root string) string { return filepath.Join(workspace.Root(root), "runtime", "locks") }

// Load 读取任务权威状态。
func Load(root, id string) (*Task, error) {
	var t Task
	if err := persistence.ReadJSON(Path(root, id), &t); err != nil {
		return nil, err
	}
	if t.SchemaVersion > persistence.CurrentSchemaVersion {
		return nil, fmt.Errorf("task schema_version %d newer than supported", t.SchemaVersion)
	}
	return &t, nil
}

// Save 在文件锁内以 rev 乐观并发写入。expectedRev 是写入前期望的现有 rev（新建为 0）。
func Save(root string, t *Task, expectedRev int) error {
	lock, err := platform.AcquireLock(lockDir(root), "task-"+t.ID, t.Owner.Agent, 30*time.Second, 5*time.Second)
	if err != nil {
		return fmt.Errorf("task lock busy: %w", err)
	}
	defer lock.Release()

	if existing, err := Load(root, t.ID); err == nil {
		if existing.Rev != expectedRev {
			return fmt.Errorf("rev conflict: existing %d, expected %d", existing.Rev, expectedRev)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	return persistence.WriteJSON(Path(root, t.ID), t, 0o644)
}

// List 返回全部任务（按 ID 排序由调用方处理）。
func List(root string) ([]*Task, error) {
	entries, err := os.ReadDir(Dir(root))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var tasks []*Task
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		t, err := Load(root, e.Name())
		if err != nil {
			continue
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}
