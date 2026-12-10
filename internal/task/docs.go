package task

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/platform"
)

func taskDir(root, id string) string { return filepath.Join(Dir(root), id) }

func writeIfAbsent(path, content string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	return platform.AtomicWrite(path, []byte(content), 0o644)
}

// EnsureDocs 按任务等级生成文档骨架，不覆盖已有文件。
func EnsureDocs(root string, t *Task) error {
	dir := taskDir(root, t.ID)
	header := fmt.Sprintf("# %s\n\n- Task ID: %s\n- 更新时间: %s\n- 当前状态: %s\n- 相关分支: %s\n- 相关 Commit: %s\n- 相关测试结果: 见 VALIDATION.md\n",
		t.Title, t.ID, t.UpdatedAt.Format(time.RFC3339), t.Status, t.Branch, strings.Join(t.Commits, ", "))

	if err := writeIfAbsent(filepath.Join(dir, "TASK.md"), header+"\n## 目标\n\n"+t.Title+"\n\n## 验收标准\n\n（待补充）\n"); err != nil {
		return err
	}
	if err := writeIfAbsent(filepath.Join(dir, "VALIDATION.md"), header+"\n## 测试证据\n\n（尚无）\n"); err != nil {
		return err
	}
	if t.Level == LevelStandard || t.Level == LevelDeep {
		if err := writeIfAbsent(filepath.Join(dir, "PLAN.md"), header+"\n## 阶段\n\n（待补充）\n"); err != nil {
			return err
		}
		if err := writeIfAbsent(filepath.Join(dir, "PROGRESS.md"), header+"\n## 已完成\n\n## 进行中\n\n## 剩余\n"); err != nil {
			return err
		}
	}
	if t.Level == LevelDeep {
		for name, body := range map[string]string{
			"CHECKPOINT.md": "\n## 最近可恢复状态\n\n（待生成）\n",
			"DECISIONS.md":  "\n## 技术决策\n\n（待补充）\n",
			"HANDOFF.md":    "\n## 交接\n\n（待生成）\n",
			"REPORT.md":     "\n## Final Report\n\n（待生成）\n",
		} {
			if err := writeIfAbsent(filepath.Join(dir, name), header+body); err != nil {
				return err
			}
		}
	}
	return nil
}

// Checkpoint 生成检查点快照并更新任务。
func Checkpoint(root, id, agent string) (*Task, error) {
	t, err := Load(root, id)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Checkpoint\n\n- Task ID: %s\n- 当前状态: %s\n- 当前阶段: %s\n- 更新时间: %s\n", t.ID, t.Status, t.CurrentPhase, time.Now().UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "- 当前分支: %s\n- 最新 Commit: %s\n", t.Branch, strings.Join(t.Commits, ", "))
	fmt.Fprintf(&b, "\n## 已完成\n\n%s\n\n## 未完成\n\n%s\n", strings.Join(t.CompletedItems, "\n"), strings.Join(t.RemainingItems, "\n"))
	fmt.Fprintf(&b, "\n## 测试情况\n\n等级 %s；证据 %s\n", t.TestLevel, strings.Join(t.TestEvidenceRefs, ", "))
	fmt.Fprintf(&b, "\n## 已知问题\n\n%s\n\n## 下一步\n\n（由 Agent 补充）\n", strings.Join(t.Blockers, "\n"))
	if err := platform.AtomicWrite(filepath.Join(taskDir(root, id), "CHECKPOINT.md"), []byte(b.String()), 0o644); err != nil {
		return nil, err
	}
	t.LastCheckpoint = "CHECKPOINT.md"
	t.Rev++
	t.UpdatedAt = time.Now().UTC()
	if err := Save(root, t, t.Rev-1); err != nil {
		return nil, err
	}
	return t, nil
}

// Handoff 生成交接记录并转移所有者。
func Handoff(root, id, from, to string) (*Task, error) {
	t, err := Load(root, id)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Handoff\n\n- Task ID: %s\n- 原 Agent: %s\n- 接管 Agent: %s\n- 更新时间: %s\n", t.ID, from, to, time.Now().UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "- 当前分支: %s\n- 最新 Commit: %s\n", t.Branch, strings.Join(t.Commits, ", "))
	fmt.Fprintf(&b, "\n## 目标\n\n%s\n\n## 进度\n\n%s\n\n## 已完成测试\n\n%s\n\n## 未解决问题\n\n%s\n\n## 下一步\n\n（由接管 Agent 补充）\n",
		t.Title, strings.Join(t.CompletedItems, "\n"), strings.Join(t.TestEvidenceRefs, ", "), strings.Join(t.Blockers, "\n"))
	if err := platform.AtomicWrite(filepath.Join(taskDir(root, id), "HANDOFF.md"), []byte(b.String()), 0o644); err != nil {
		return nil, err
	}
	t.Owner.Agent = to
	t.Rev++
	t.UpdatedAt = time.Now().UTC()
	if err := Save(root, t, t.Rev-1); err != nil {
		return nil, err
	}
	return t, nil
}
