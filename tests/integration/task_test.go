package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/chenfengyimei/vibecoding-framework/internal/task"
)

func gitCmd(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func initRepo(t *testing.T, dir string) {
	t.Helper()
	gitCmd(t, dir, "init", "-b", "main")
}

// L01/L02/L03/L04：Deep 结构、检查点、持久化与新会话恢复。
func TestL01ToL04DeepCheckpointResume(t *testing.T) {
	root := t.TempDir()
	initRepo(t, root)
	tk, err := task.New(root, "refactor", task.LevelDeep, "high", "codex", "win")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := task.Checkpoint(root, tk.ID, "codex"); err != nil {
		t.Fatal(err)
	}
	// 模拟新会话：重新 Load + Resume。
	info, err := task.Resume(root, tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !info.CheckpointExists || info.Task.ID != tk.ID {
		t.Fatalf("L04 resume failed: %+v", info)
	}
	if _, err := os.Stat(filepath.Join(task.Dir(root), tk.ID, "PLAN.md")); err != nil {
		t.Fatal("L01 deep structure missing PLAN.md")
	}
}

// L09：恢复后已完成项不重复，剩余项保持待办。
func TestL09NoRepeatCompleted(t *testing.T) {
	root := t.TempDir()
	initRepo(t, root)
	tk, err := task.New(root, "resume-items", task.LevelDeep, "high", "codex", "win")
	if err != nil {
		t.Fatal(err)
	}
	tk.CompletedItems = []string{"step-1", "step-2"}
	tk.RemainingItems = []string{"step-3"}
	tk.Rev++
	if err := task.Save(root, tk, tk.Rev-1); err != nil {
		t.Fatal(err)
	}
	if _, err := task.Checkpoint(root, tk.ID, "codex"); err != nil {
		t.Fatal(err)
	}
	info, err := task.Resume(root, tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(info.Task.CompletedItems) != 2 || len(info.Task.RemainingItems) != 1 {
		t.Fatalf("L09 items lost on resume: %+v", info.Task)
	}
	for _, item := range info.Task.RemainingItems {
		for _, done := range info.Task.CompletedItems {
			if item == done {
				t.Fatalf("L09 completed item still pending: %s", item)
			}
		}
	}
}

// L05：更换 Agent 成功读取交接记录。
func TestL05Handoff(t *testing.T) {
	root := t.TempDir()
	tk, err := task.New(root, "x", task.LevelStandard, "medium", "codex", "win")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := task.Handoff(root, tk.ID, "codex", "dsh"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(task.Dir(root), tk.ID, "HANDOFF.md"))
	if err != nil || len(data) == 0 {
		t.Fatal("L05 handoff file missing")
	}
	loaded, _ := task.Load(root, tk.ID)
	if loaded.Owner.Agent != "dsh" {
		t.Fatalf("L05 owner not transferred: %s", loaded.Owner.Agent)
	}
}

// L06：更换设备通过 Git 恢复任务状态。
func TestL06CrossDeviceViaGit(t *testing.T) {
	src := t.TempDir()
	initRepo(t, src)
	tk, err := task.New(src, "cross", task.LevelStandard, "medium", "codex", "win")
	if err != nil {
		t.Fatal(err)
	}
	gitCmd(t, src, "add", ".vibecoding")
	gitCmd(t, src, "commit", "-m", "state")
	dst := t.TempDir()
	gitCmd(t, dst, "clone", src, ".")
	info, err := task.Resume(dst, tk.ID)
	if err != nil || info.Task.ID != tk.ID {
		t.Fatalf("L06 cross-device resume failed: %v", err)
	}
}

// L07/L08：阻塞进入 BLOCKED，解除恢复原状态。
func TestL07L08BlockUnblock(t *testing.T) {
	root := t.TempDir()
	tk, err := task.New(root, "x", task.LevelQuick, "medium", "a", "win")
	if err != nil {
		t.Fatal(err)
	}
	for _, to := range []string{task.StatusAnalyzing, task.StatusPlanned, task.StatusReady, task.StatusInProgress} {
		if err := task.Transition(tk, to, ""); err != nil {
			t.Fatal(err)
		}
		task.Save(root, tk, tk.Rev-1)
	}
	if err := task.Transition(tk, task.StatusBlocked, "dep missing"); err != nil {
		t.Fatal(err)
	}
	task.Save(root, tk, tk.Rev-1)
	if tk.Status != task.StatusBlocked {
		t.Fatal("L07 not blocked")
	}
	if err := task.Transition(tk, task.StatusInProgress, "resolved"); err != nil {
		t.Fatal(err)
	}
	task.Save(root, tk, tk.Rev-1)
	if tk.Status != task.StatusInProgress {
		t.Fatal("L08 not restored")
	}
}

// L10：检查点分支与实际不一致时识别差异。
func TestL10CheckpointMismatch(t *testing.T) {
	root := t.TempDir()
	initRepo(t, root)
	tk, err := task.New(root, "x", task.LevelQuick, "medium", "a", "win")
	if err != nil {
		t.Fatal(err)
	}
	tk.Branch = "vcf/other-branch"
	tk.Rev++
	if err := task.Save(root, tk, tk.Rev-1); err != nil {
		t.Fatal(err)
	}
	info, err := task.Resume(root, tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	if info.BranchMatch {
		t.Fatal("L10 mismatch not detected")
	}
}
