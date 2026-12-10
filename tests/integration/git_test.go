package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chenfengyimei/vibecoding-framework/internal/collaboration"
	"github.com/chenfengyimei/vibecoding-framework/internal/config"
	"github.com/chenfengyimei/vibecoding-framework/internal/git"
	"github.com/chenfengyimei/vibecoding-framework/internal/gitgov"
	"github.com/chenfengyimei/vibecoding-framework/internal/task"
)

func gitEnv(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_AUTHOR_NAME", "t")
	t.Setenv("GIT_AUTHOR_EMAIL", "t@t")
	t.Setenv("GIT_COMMITTER_NAME", "t")
	t.Setenv("GIT_COMMITTER_EMAIL", "t@t")
}

func setupRepo(t *testing.T) string {
	t.Helper()
	gitEnv(t)
	root := t.TempDir()
	gitCmd(t, root, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, root, "add", "README.md")
	gitCmd(t, root, "commit", "-m", "init")
	return root
}

func newTask(t *testing.T, root string) *task.Task {
	t.Helper()
	tk, err := task.New(root, "feat", task.LevelStandard, "medium", "agent", "win")
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// M05 回归：检查点提交会把 SHA 回写 task.json，门禁不得因此永远判脏。
func TestM05IntegratorAfterCheckpointCommit(t *testing.T) {
	root := setupRepo(t)
	tk := newTask(t, root)
	if _, err := gitgov.Start(root, tk.ID, "main", "gate"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "src/a.txt", "a\n")
	if _, err := gitgov.Commit(root, tk.ID, "feat: a", []string{"src/"}); err != nil {
		t.Fatal(err)
	}
	loaded, _ := task.Load(root, tk.ID)
	loaded.Status = task.StatusReview
	loaded.Rev++
	if err := task.Save(root, loaded, loaded.Rev-1); err != nil {
		t.Fatal(err)
	}
	rep, err := collaboration.IntegratorCheck(root, tk.ID, "main")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Dirty || !rep.Allowed {
		t.Fatalf("M05 gate blocked by engine-written state: %+v", rep)
	}
	// 已跟踪的项目源码未提交改动仍必须阻断。
	writeFile(t, root, "src/a.txt", "a modified\n")
	rep2, err := collaboration.IntegratorCheck(root, tk.ID, "main")
	if err != nil {
		t.Fatal(err)
	}
	if !rep2.Dirty || rep2.Allowed {
		t.Fatalf("M05 uncommitted source must block: %+v", rep2)
	}
}

// 集成回归：框架状态已被跟踪时，检查点写回的 task.json 不得阻止切换分支。
func TestIntegrateWithTrackedFrameworkState(t *testing.T) {
	root := setupRepo(t)
	tk := newTask(t, root)
	gitCmd(t, root, "add", ".vibecoding")
	gitCmd(t, root, "commit", "-m", "chore: track framework state")
	if _, err := gitgov.Start(root, tk.ID, "main", "tracked"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "src/a.txt", "a\n")
	if _, err := gitgov.Commit(root, tk.ID, "feat: a", []string{"src/"}); err != nil {
		t.Fatal(err)
	}
	if _, err := gitgov.Integrate(root, tk.ID, "main"); err != nil {
		t.Fatalf("integrate blocked by engine state: %v", err)
	}
	branch, _ := git.CurrentBranch(root)
	if branch != "main" {
		t.Fatalf("integrate did not land on main: %s", branch)
	}
	if _, err := os.Stat(filepath.Join(root, "src", "a.txt")); err != nil {
		t.Fatal("merged content missing on main")
	}
}

// 集成保护：已跟踪的项目源码改动会被 checkout 覆盖，必须拒绝且不裹带用户工作。
func TestIntegrateRefusesUncommittedSource(t *testing.T) {
	root := setupRepo(t)
	tk := newTask(t, root)
	gitCmd(t, root, "add", ".vibecoding")
	gitCmd(t, root, "commit", "-m", "chore: track framework state")
	if _, err := gitgov.Start(root, tk.ID, "main", "guarded"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "src/a.txt", "a\n")
	if _, err := gitgov.Commit(root, tk.ID, "feat: a", []string{"src/"}); err != nil {
		t.Fatal(err)
	}
	// README.md 已被跟踪，修改它才是会被覆盖的真实风险。
	writeFile(t, root, "README.md", "# demo\n\nuser work in progress\n")
	writeFile(t, root, "user-scratch.txt", "untracked scratch\n")
	if _, err := gitgov.Integrate(root, tk.ID, "main"); err == nil {
		t.Fatal("integrate must refuse with uncommitted tracked user work")
	}
	branch, _ := git.CurrentBranch(root)
	if branch == "main" {
		t.Fatal("integrate switched branch despite uncommitted user work")
	}
	data, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil || !strings.Contains(string(data), "user work in progress") {
		t.Fatal("user work lost")
	}
	if _, err := os.Stat(filepath.Join(root, "user-scratch.txt")); err != nil {
		t.Fatal("untracked scratch lost")
	}
}

// 未跟踪的无关文件不阻断集成，也不被提交。
func TestIntegrateKeepsUntrackedUnrelated(t *testing.T) {
	root := setupRepo(t)
	tk := newTask(t, root)
	if _, err := gitgov.Start(root, tk.ID, "main", "untracked"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "src/a.txt", "a\n")
	writeFile(t, root, "unrelated.txt", "not owned\n")
	if _, err := gitgov.Commit(root, tk.ID, "feat: a", []string{"src/"}); err != nil {
		t.Fatal(err)
	}
	if _, err := gitgov.Integrate(root, tk.ID, "main"); err != nil {
		t.Fatalf("untracked unrelated file must not block integrate: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "unrelated.txt")); err != nil {
		t.Fatal("unrelated file lost")
	}
	cmd := exec.Command("git", "ls-files", "--cached")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "unrelated.txt") {
		t.Fatal("unrelated file was committed")
	}
}

// 集成前置条件失败不得留下 journal，否则会误报可恢复状态。
func TestIntegrateFailureLeavesNoJournal(t *testing.T) {
	root := setupRepo(t)
	tk := newTask(t, root)
	gitCmd(t, root, "add", ".vibecoding")
	gitCmd(t, root, "commit", "-m", "chore: track framework state")
	if _, err := gitgov.Start(root, tk.ID, "main", "journal"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "src/a.txt", "a\n")
	if _, err := gitgov.Commit(root, tk.ID, "feat: a", []string{"src/"}); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "README.md", "# demo\n\ntracked user edit\n")
	if _, err := gitgov.Integrate(root, tk.ID, "main"); err == nil {
		t.Fatal("expected refusal")
	}
	journal := filepath.Join(root, ".vibecoding", "runtime", "temporary", tk.ID+".journal.json")
	if _, err := os.Stat(journal); !os.IsNotExist(err) {
		t.Fatalf("journal leaked after refused integrate: %v", err)
	}
}

// G01：创建任务自动创建任务分支。
func TestG01TaskBranch(t *testing.T) {
	root := setupRepo(t)
	tk := newTask(t, root)
	updated, err := gitgov.Start(root, tk.ID, "main", "feat")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(updated.Branch, "vcf/") || !git.BranchExists(root, updated.Branch) {
		t.Fatalf("G01 branch not created: %s", updated.Branch)
	}
}

// G02：并行任务创建独立 Worktree。
func TestG02ParallelWorktree(t *testing.T) {
	root := setupRepo(t)
	t1 := newTask(t, root)
	t2, err := task.New(root, "feat2", task.LevelStandard, "medium", "agent", "win")
	if err != nil {
		t.Fatal(err)
	}
	p1, err := gitgov.Worktree(root, t1.ID, "a")
	if err != nil {
		t.Fatal(err)
	}
	p2, err := gitgov.Worktree(root, t2.ID, "b")
	if err != nil {
		t.Fatal(err)
	}
	if p1 == p2 {
		t.Fatal("G02 worktrees not independent")
	}
	if _, err := os.Stat(p1); err != nil {
		t.Fatal("G02 worktree1 missing")
	}
	if _, err := os.Stat(p2); err != nil {
		t.Fatal("G02 worktree2 missing")
	}
}

// G03/G12：存在用户未提交修改时不覆盖、不提交无关修改。
func TestG03G12UserChangesProtected(t *testing.T) {
	root := setupRepo(t)
	tk := newTask(t, root)
	gitgov.Start(root, tk.ID, "main", "feat")
	writeFile(t, root, "owned.txt", "task work\n")
	writeFile(t, root, "user.txt", "user work\n")
	if _, err := gitgov.Commit(root, tk.ID, "feat: work", []string{"owned.txt"}); err != nil {
		t.Fatal(err)
	}
	lines, _ := git.StatusLines(root)
	foundUser := false
	for _, l := range lines {
		if strings.Contains(l, "user.txt") {
			foundUser = true
		}
		if strings.Contains(l, "owned.txt") {
			t.Fatal("G12 owned file should be committed")
		}
	}
	if !foundUser {
		t.Fatal("G03 user change should remain uncommitted")
	}
}

// G04：阶段性提交内容符合任务范围且含任务 ID。
func TestG04CommitScope(t *testing.T) {
	root := setupRepo(t)
	tk := newTask(t, root)
	gitgov.Start(root, tk.ID, "main", "feat")
	writeFile(t, root, "a.txt", "a\n")
	sha, err := gitgov.Commit(root, tk.ID, "feat: add a", []string{"a.txt"})
	if err != nil || sha == "" {
		t.Fatalf("G04 commit: %v", err)
	}
	out, _ := git.HeadCommit(root)
	if out != sha {
		t.Fatal("G04 head mismatch")
	}
}

// G05/G06：Push 成功更新远程；失败保留本地提交。
func TestG05G06Push(t *testing.T) {
	root := setupRepo(t)
	bare := t.TempDir()
	gitCmd(t, bare, "init", "--bare")
	gitCmd(t, root, "remote", "add", "origin", bare)
	tk := newTask(t, root)
	gitgov.Start(root, tk.ID, "main", "feat")
	tk, _ = task.Load(root, tk.ID)
	writeFile(t, root, "a.txt", "a\n")
	gitgov.Commit(root, tk.ID, "feat: a", []string{"a.txt"})

	if err := gitgov.Push(root, tk.ID); err != nil {
		t.Fatalf("G05 push: %v", err)
	}
	gitCmd(t, root, "fetch", "origin")
	if !git.BranchExists(root, "origin/"+tk.Branch) {
		t.Fatal("G05 remote branch not updated")
	}

	// G06：破坏远程后 push 失败，本地提交保留。
	headBefore, _ := git.HeadCommit(root)
	gitCmd(t, root, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "nonexistent"))
	writeFile(t, root, "b.txt", "b\n")
	gitgov.Commit(root, tk.ID, "feat: b", []string{"b.txt"})
	headAfterCommit, _ := git.HeadCommit(root)
	if err := gitgov.Push(root, tk.ID); err == nil {
		t.Fatal("G06 expected push failure")
	}
	headAfter, _ := git.HeadCommit(root)
	if headAfter != headAfterCommit || headAfter == headBefore {
		t.Fatal("G06 local commit not preserved")
	}
}

// G08/G09：Merge 冲突生成报告，原任务分支完整保留。
func TestG08G09Conflict(t *testing.T) {
	root := setupRepo(t)
	tk := newTask(t, root)
	gitgov.Start(root, tk.ID, "main", "feat")
	tk, _ = task.Load(root, tk.ID)
	writeFile(t, root, "conflict.txt", "task version\n")
	gitgov.Commit(root, tk.ID, "feat: conflict", []string{"conflict.txt"})
	// 在 main 上制造冲突修改。
	gitCmd(t, root, "checkout", "main")
	writeFile(t, root, "conflict.txt", "main version\n")
	gitCmd(t, root, "add", "conflict.txt")
	gitCmd(t, root, "commit", "-m", "main change")
	gitCmd(t, root, "checkout", tk.Branch)

	report, err := gitgov.Integrate(root, tk.ID, "main")
	if err == nil || report == nil || len(report.Files) == 0 {
		t.Fatalf("G08 conflict report expected: %v %+v", err, report)
	}
	branch, _ := git.CurrentBranch(root)
	if branch != tk.Branch || !git.BranchExists(root, tk.Branch) {
		t.Fatalf("G09 original branch not preserved: %s", branch)
	}
	if _, err := os.Stat(filepath.Join(root, ".vibecoding", "state", "integrations", tk.ID+"-conflict.md")); err != nil {
		t.Fatal("G08 conflict report file missing")
	}
}

// G10：删除未合并分支被阻止。
func TestG10DeleteUnmergedBlocked(t *testing.T) {
	root := setupRepo(t)
	tk := newTask(t, root)
	gitgov.Start(root, tk.ID, "main", "feat")
	writeFile(t, root, "a.txt", "a\n")
	gitgov.Commit(root, tk.ID, "feat: a", []string{"a.txt"})
	if _, err := gitgov.Cleanup(root, tk.ID); err == nil {
		t.Fatal("G10 unmerged deletion should be blocked")
	}
}

// G11：Force Push 默认拒绝。
func TestG11ForcePushRefused(t *testing.T) {
	root := setupRepo(t)
	cfg, _, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if git.Check("force-push", cfg).Allowed {
		t.Fatal("G11 force push should be refused")
	}
	if git.Check("reset-hard", cfg).Allowed {
		t.Fatal("G11 reset-hard should be refused")
	}
}

// G07：分支落后检测并安全同步。
func TestG07BehindSync(t *testing.T) {
	root := setupRepo(t)
	bare := t.TempDir()
	gitCmd(t, bare, "init", "--bare")
	gitCmd(t, root, "remote", "add", "origin", bare)
	tk := newTask(t, root)
	gitgov.Start(root, tk.ID, "main", "feat")
	tk, _ = task.Load(root, tk.ID)
	writeFile(t, root, "a.txt", "a\n")
	gitgov.Commit(root, tk.ID, "feat: a", []string{"a.txt"})
	gitgov.Push(root, tk.ID)

	clone := t.TempDir()
	gitCmd(t, clone, "clone", bare, ".")
	gitCmd(t, clone, "checkout", tk.Branch)
	writeFile(t, clone, "remote.txt", "remote\n")
	gitCmd(t, clone, "add", "remote.txt")
	gitCmd(t, clone, "commit", "-m", "remote change")
	gitCmd(t, clone, "push", "origin", tk.Branch)

	behind, err := gitgov.Sync(root, tk.ID)
	if err != nil {
		t.Fatalf("G07 sync: %v", err)
	}
	if behind < 1 {
		t.Fatalf("G07 behind not detected: %d", behind)
	}
}
