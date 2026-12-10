package task

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/chenfengyimei/vibecoding-framework/internal/platform"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

// Board 重新生成全局任务看板 WORKBOARD.md。
func Board(root string) error {
	tasks, err := List(root)
	if err != nil {
		return err
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].ID < tasks[j].ID })
	var b strings.Builder
	b.WriteString("# WORKBOARD\n\n| Task ID | 标题 | 等级 | 状态 | 所有者 | 分支 | 更新时间 |\n| --- | --- | --- | --- | --- | --- | --- |\n")
	for _, t := range tasks {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s |\n",
			t.ID, t.Title, t.Level, t.Status, t.Owner.Agent, t.Branch, t.UpdatedAt.Format("2006-01-02 15:04"))
	}
	return platform.AtomicWrite(filepath.Join(workspace.Root(root), "state", "WORKBOARD.md"), []byte(b.String()), 0o644)
}

// Archive 将 DONE 任务转为 ARCHIVED 并移动到 archive 目录。
func Archive(root, id string) (*Task, error) {
	t, err := Load(root, id)
	if err != nil {
		return nil, err
	}
	if t.Status != StatusDone {
		return nil, fmt.Errorf("only DONE tasks can be archived, current %s", t.Status)
	}
	if err := Transition(t, StatusArchived, "archive"); err != nil {
		return nil, err
	}
	if err := Save(root, t, t.Rev-1); err != nil {
		return nil, err
	}
	src := taskDir(root, id)
	dst := filepath.Join(workspace.Root(root), "state", "archive", id)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return nil, err
	}
	if err := os.Rename(src, dst); err != nil {
		return nil, err
	}
	return t, nil
}
