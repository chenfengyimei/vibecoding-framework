// Package compatibility 验证跨平台可机器判定项 P01–P05（SPEC 第十八章）。
// 需要真实 Windows/macOS 的部分由 CI 四平台矩阵覆盖，见 docs/release/GATE_MATRIX.md。
package compatibility

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chenfengyimei/vibecoding-framework/internal/acceptance"
	"github.com/chenfengyimei/vibecoding-framework/internal/bootstrap"
	"github.com/chenfengyimei/vibecoding-framework/internal/git"
	"github.com/chenfengyimei/vibecoding-framework/internal/gitgov"
	"github.com/chenfengyimei/vibecoding-framework/internal/task"
	vtesting "github.com/chenfengyimei/vibecoding-framework/internal/testing"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
	"github.com/chenfengyimei/vibecoding-framework/resources"
)

func gitCmd(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

func repo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	// 进程级身份：gitgov 在进程内调用 git，只给子进程 env 在 CI 上会因缺身份失败。
	t.Setenv("GIT_AUTHOR_NAME", "t")
	t.Setenv("GIT_AUTHOR_EMAIL", "t@t")
	t.Setenv("GIT_COMMITTER_NAME", "t")
	t.Setenv("GIT_COMMITTER_EMAIL", "t@t")
	root := t.TempDir()
	if _, err := bootstrap.Init(resources.FS, root, bootstrap.InitOptions{GitInit: true}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, root, "add", "README.md")
	gitCmd(t, root, "commit", "-m", "chore: seed")
	return root
}

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// P01：物化产物统一 LF，MANIFEST 路径统一 slash，与宿主平台无关。
func TestP01NormalizedOutput(t *testing.T) {
	root := repo(t)
	var m workspace.Manifest
	data, err := os.ReadFile(filepath.Join(workspace.Root(root), "MANIFEST.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "\\\\") {
		t.Fatal("MANIFEST contains escaped backslash paths")
	}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	for _, f := range m.Files {
		if strings.Contains(f.Path, "\\") {
			t.Fatalf("P01 non-slash manifest path: %s", f.Path)
		}
	}
	err = filepath.WalkDir(workspace.Root(root), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if filepath.Ext(p) != ".md" && filepath.Ext(p) != ".json" {
			return nil
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		if strings.Contains(string(b), "\r\n") {
			t.Errorf("P01 CRLF in materialized file: %s", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// P01b：框架目录关闭 EOL 转换，检出后 MANIFEST 校验和仍成立（Windows autocrlf）。
func TestP01EOLStableAcrossCheckout(t *testing.T) {
	root := repo(t)
	gitCmd(t, root, "config", "core.autocrlf", "true")
	gitCmd(t, root, "add", ".vibecoding")
	gitCmd(t, root, "commit", "-m", "chore: track framework")
	gitCmd(t, root, "checkout", "-q", "-b", "eol-probe")
	gitCmd(t, root, "checkout", "-q", "main")

	data, err := os.ReadFile(filepath.Join(workspace.Root(root), "core", "PRINCIPLES.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "\r\n") {
		t.Fatal("P01 checkout converted framework file to CRLF")
	}
	rep, err := acceptance.Run(root, "upgrade", false)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.OK {
		for _, c := range rep.Cases {
			if !c.OK {
				t.Errorf("P01 %s failed after checkout: %s", c.ID, c.Message)
			}
		}
	}
}

// P02：Worktree 在独立目录检出任务分支，主工作区保持在基础分支。
func TestP02WorktreeState(t *testing.T) {
	root := repo(t)
	tk, err := task.New(root, "wt", task.LevelQuick, "medium", "agent", "host")
	if err != nil {
		t.Fatal(err)
	}
	path, err := gitgov.Worktree(root, tk.ID, "wt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(path, ".git")); err != nil {
		t.Fatalf("P02 worktree missing git link: %v", err)
	}
	branch, err := git.CurrentBranch(path)
	if err != nil || !strings.HasPrefix(branch, "vcf/") {
		t.Fatalf("P02 worktree branch wrong: %q %v", branch, err)
	}
	mainBranch, _ := git.CurrentBranch(root)
	if mainBranch != "main" {
		t.Fatalf("P02 main workspace left main: %s", mainBranch)
	}
}

// P03：同一远程分支交接后状态可被另一工作区读取。
func TestP03HandoffViaSharedRemote(t *testing.T) {
	root := repo(t)
	bare := t.TempDir()
	gitCmd(t, bare, "init", "--bare")
	gitCmd(t, root, "remote", "add", "origin", bare)

	tk, err := task.New(root, "handoff", task.LevelStandard, "medium", "agentA", "hostA")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gitgov.Start(root, tk.ID, "main", "handoff"); err != nil {
		t.Fatal(err)
	}
	tk, _ = task.Load(root, tk.ID)
	write(t, root, "src/a.txt", "a\n")
	if _, err := gitgov.Commit(root, tk.ID, "feat: a", []string{"src/"}); err != nil {
		t.Fatal(err)
	}
	if _, err := task.Handoff(root, tk.ID, "agentA", "agentB"); err != nil {
		t.Fatal(err)
	}
	// 状态随任务分支一起推送，另一设备才能接管。
	gitCmd(t, root, "add", ".vibecoding")
	gitCmd(t, root, "commit", "-m", "chore: state")
	if err := gitgov.Push(root, tk.ID); err != nil {
		t.Fatal(err)
	}

	other := t.TempDir()
	gitCmd(t, other, "clone", "-q", bare, ".")
	gitCmd(t, other, "fetch", "origin", tk.Branch)
	gitCmd(t, other, "checkout", "-q", tk.Branch)
	if _, err := os.Stat(filepath.Join(other, ".vibecoding", "state", "tasks", tk.ID, "task.json")); err != nil {
		t.Fatalf("P03 task state not transferred via remote: %v", err)
	}
	handed, err := task.Load(other, tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	if handed.Owner.Agent != "agentB" {
		t.Fatalf("P03 handoff owner not persisted: %+v", handed.Owner)
	}
}

// P04：目录归属在增量修改下仍生效，路径分隔符与大小写按平台归一。
func TestP04OwnedPathMatching(t *testing.T) {
	root := repo(t)
	tk, err := task.New(root, "owned", task.LevelStandard, "medium", "agent", "host")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gitgov.Start(root, tk.ID, "main", "owned"); err != nil {
		t.Fatal(err)
	}
	// src/ 已有跟踪文件，后续只改其中一个文件。
	write(t, root, "src/a.txt", "v1\n")
	write(t, root, "other.txt", "outside\n")
	gitCmd(t, root, "add", "src/a.txt")
	gitCmd(t, root, "commit", "-m", "chore: track src")

	write(t, root, "src/a.txt", "v2\n")
	owned := []string{"src" + string(filepath.Separator)}
	if _, err := gitgov.Commit(root, tk.ID, "fix: a", owned); err != nil {
		t.Fatalf("P04 directory ownership failed on incremental change: %v", err)
	}
	lines, _ := git.StatusLines(root)
	for _, l := range lines {
		if strings.Contains(l, "other.txt") {
			return
		}
	}
	t.Fatal("P04 unrelated file was committed")
}

// P04b：归属目录内的敏感文件不得被整目录 add 带入提交。
func TestP04SensitiveInsideOwnedDir(t *testing.T) {
	root := repo(t)
	tk, err := task.New(root, "sensitive", task.LevelStandard, "medium", "agent", "host")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gitgov.Start(root, tk.ID, "main", "sensitive"); err != nil {
		t.Fatal(err)
	}
	write(t, root, "config/app.json", "{}\n")
	write(t, root, "config/.env", "SECRET=1\n")
	if _, err := gitgov.Commit(root, tk.ID, "feat: config", []string{"config/"}); err != nil {
		t.Fatal(err)
	}
	// 只看已跟踪文件：未跟踪的 .env 允许留在工作区，但不得进入提交。
	cmd := exec.Command("git", "ls-files", "--cached")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range strings.Split(string(out), "\n") {
		if strings.HasSuffix(strings.TrimSpace(f), ".env") {
			t.Fatalf("P04 sensitive file committed: %s", f)
		}
	}
	if !strings.Contains(string(out), "config/app.json") {
		t.Fatalf("P04 owned non-sensitive file not committed:\n%s", out)
	}
}

// P05：缓存键按环境隔离，跨平台/运行时/配置不复用结果。
func TestP05CacheEnvironmentIsolation(t *testing.T) {
	base := vtesting.CacheInput{
		Command: "go test ./...", Scope: "pkg", SourceFingerprint: "src",
		TestFingerprint: "tst", LockHash: "lock", Runtime: "go1.23", OSArch: "linux/amd64",
		ConfigHash: "cfg", DataFingerprint: "data",
	}
	key := vtesting.CacheKey(base)
	if vtesting.CacheKey(base) != key {
		t.Fatal("P05 cache key not stable for identical input")
	}
	variants := map[string]func(*vtesting.CacheInput){
		"os_arch":    func(in *vtesting.CacheInput) { in.OSArch = "windows/amd64" },
		"runtime":    func(in *vtesting.CacheInput) { in.Runtime = "go1.24" },
		"config":     func(in *vtesting.CacheInput) { in.ConfigHash = "cfg2" },
		"lock":       func(in *vtesting.CacheInput) { in.LockHash = "lock2" },
		"data":       func(in *vtesting.CacheInput) { in.DataFingerprint = "data2" },
		"test_files": func(in *vtesting.CacheInput) { in.TestFingerprint = "tst2" },
	}
	for name, mutate := range variants {
		in := base
		mutate(&in)
		if vtesting.CacheKey(in) == key {
			t.Errorf("P05 %s change must invalidate cache key", name)
		}
	}
}
