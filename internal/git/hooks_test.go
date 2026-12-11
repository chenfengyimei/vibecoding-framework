package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/chenfengyimei/vibecoding-framework/internal/config"
)

func loadForTest(root string) (config.Config, []string, error) { return config.Load(root) }

// buildCLI 构建真实 vcf 二进制。钩子薄壳只能执行真实 CLI，
// 用测试二进制冒充无法证明门禁在真实 git 流程中生效。
func buildCLI(t *testing.T) string {
	t.Helper()
	name := "vcf"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(t.TempDir(), name)
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/vcf")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	return bin
}

// initRepo 建立带一次提交的临时仓库，避免依赖真实项目。
func initRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	mustGit(t, root, "init", "-b", "main")
	mustGit(t, root, "config", "user.email", "t@example.com")
	mustGit(t, root, "config", "user.name", "t")
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, root, "add", "a.txt")
	mustGit(t, root, "commit", "-m", "chore: init")
	return root
}

func mustGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func tryGit(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestPreCommitBlocksProtectedBranch(t *testing.T) {
	root := initRepo(t)
	cfg, _, err := loadForTest(root)
	if err != nil {
		t.Fatal(err)
	}
	d := preCommit(root, cfg)
	if d.Allowed || d.Code != 6 {
		t.Fatalf("受保护分支上的提交应被拒绝: %+v", d)
	}
	if !strings.Contains(d.Reason, "protected") {
		t.Fatalf("原因不明确: %s", d.Reason)
	}
}

func TestPreCommitAllowsTaskBranch(t *testing.T) {
	root := initRepo(t)
	mustGit(t, root, "checkout", "-b", "vcf/task-20261211-001-x")
	cfg, _, err := loadForTest(root)
	if err != nil {
		t.Fatal(err)
	}
	if d := preCommit(root, cfg); !d.Allowed {
		t.Fatalf("任务分支应放行: %+v", d)
	}
}

// 密钥文件必须在提交前被拦住，而不是事后靠扫描发现。
func TestPreCommitBlocksSensitiveStagedFile(t *testing.T) {
	root := initRepo(t)
	mustGit(t, root, "checkout", "-b", "vcf/task-x")
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte("TOKEN=x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, root, "add", ".env")
	cfg, _, err := loadForTest(root)
	if err != nil {
		t.Fatal(err)
	}
	d := preCommit(root, cfg)
	if d.Allowed || d.Code != 6 {
		t.Fatalf("暂存的敏感文件应被拒绝: %+v", d)
	}
	if !strings.Contains(d.Reason, ".env") {
		t.Fatalf("未指明敏感文件: %s", d.Reason)
	}
}

func TestCommitMsgRequiresTaskIDOnTaskBranch(t *testing.T) {
	root := initRepo(t)
	mustGit(t, root, "checkout", "-b", "vcf/task-x")
	cfg, _, err := loadForTest(root)
	if err != nil {
		t.Fatal(err)
	}
	msg := filepath.Join(root, "MSG")
	os.WriteFile(msg, []byte("feat: no id\n"), 0o644)
	if d := commitMsg(root, cfg, msg); d.Allowed {
		t.Fatal("任务分支上缺少任务 ID 应被拒绝")
	}
	os.WriteFile(msg, []byte("feat: add x [TASK-20261211-001]\n"), 0o644)
	if d := commitMsg(root, cfg, msg); !d.Allowed {
		t.Fatalf("带任务 ID 应放行: %+v", d)
	}
}

// 非任务分支沿用项目原有提交习惯，门禁不得强加 VCF 格式。
func TestCommitMsgLeavesNonTaskBranchAlone(t *testing.T) {
	root := initRepo(t)
	mustGit(t, root, "checkout", "-b", "feature/plain")
	cfg, _, err := loadForTest(root)
	if err != nil {
		t.Fatal(err)
	}
	msg := filepath.Join(root, "MSG")
	os.WriteFile(msg, []byte("whatever the project uses\n"), 0o644)
	if d := commitMsg(root, cfg, msg); !d.Allowed {
		t.Fatalf("非任务分支被强加格式: %+v", d)
	}
}

func TestPrePushBlocksProtectedAndDeleteAndForce(t *testing.T) {
	root := initRepo(t)
	cfg, _, err := loadForTest(root)
	if err != nil {
		t.Fatal(err)
	}
	head := mustGit(t, root, "rev-parse", "HEAD")

	cases := []struct {
		name string
		line string
		want int
	}{
		{"protected", "refs/heads/vcf/x " + head + " refs/heads/main " + zeroSHA, 6},
		{"delete", "refs/heads/vcf/x " + zeroSHA + " refs/heads/vcf/x " + head, 6},
		{"task-ok", "refs/heads/vcf/x " + head + " refs/heads/vcf/x " + zeroSHA, 0},
	}
	for _, c := range cases {
		d := prePush(root, cfg, strings.NewReader(c.line+"\n"))
		if c.want == 0 && !d.Allowed {
			t.Fatalf("%s 应放行: %+v", c.name, d)
		}
		if c.want != 0 && (d.Allowed || d.Code != c.want) {
			t.Fatalf("%s 应拒绝(%d): %+v", c.name, c.want, d)
		}
	}

	// 非快进：远端提交不是本地提交的祖先，等价于强推重写共享历史。
	mustGit(t, root, "checkout", "-b", "vcf/x")
	os.WriteFile(filepath.Join(root, "b.txt"), []byte("b\n"), 0o644)
	mustGit(t, root, "add", "b.txt")
	mustGit(t, root, "commit", "-m", "feat: b [T]")
	diverged := mustGit(t, root, "rev-parse", "HEAD")
	mustGit(t, root, "checkout", "main")
	os.WriteFile(filepath.Join(root, "c.txt"), []byte("c\n"), 0o644)
	mustGit(t, root, "add", "c.txt")
	mustGit(t, root, "commit", "-m", "feat: c [T]")
	remoteTip := mustGit(t, root, "rev-parse", "HEAD")

	line := "refs/heads/vcf/x " + diverged + " refs/heads/vcf/x " + remoteTip + "\n"
	if d := prePush(root, cfg, strings.NewReader(line)); d.Allowed {
		t.Fatal("非快进推送应被拒绝")
	}
	fastForward := "refs/heads/vcf/x " + remoteTip + " refs/heads/vcf/x " + head + "\n"
	if d := prePush(root, cfg, strings.NewReader(fastForward)); !d.Allowed {
		t.Fatalf("快进推送应放行: %+v", d)
	}
}

func TestInstallUninstallNeverTouchesForeignHooks(t *testing.T) {
	root := initRepo(t)
	dir, err := HooksDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(dir, "pre-commit")
	original := "#!/bin/sh\necho user hook\n"
	if err := os.WriteFile(foreign, []byte(original), 0o755); err != nil {
		t.Fatal(err)
	}

	rep, err := InstallHooks(root, "/nonexistent/vcf")
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Skipped) != 1 || rep.Skipped[0] != "pre-commit" {
		t.Fatalf("已有钩子应被跳过: %+v", rep.Skipped)
	}
	data, _ := os.ReadFile(foreign)
	if string(data) != original {
		t.Fatal("用户自有钩子被覆盖")
	}

	if _, err := UninstallHooks(root); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(foreign)
	if string(data) != original {
		t.Fatal("卸载删除了用户自有钩子")
	}
	if _, err := os.Stat(filepath.Join(dir, "pre-push")); !os.IsNotExist(err) {
		t.Fatal("VCF 钩子未被卸载")
	}
}

func TestInstallIsIdempotent(t *testing.T) {
	root := initRepo(t)
	first, err := InstallHooks(root, "/bin/vcf")
	if err != nil {
		t.Fatal(err)
	}
	second, err := InstallHooks(root, "/bin/vcf")
	if err != nil {
		t.Fatal(err)
	}
	for i := range first.Hooks {
		a, _ := os.ReadFile(first.Hooks[i].Path)
		b, _ := os.ReadFile(second.Hooks[i].Path)
		if string(a) != string(b) {
			t.Fatalf("%s 重复安装内容不一致", first.Hooks[i].Name)
		}
	}
}

func TestHooksRespectCoreHooksPath(t *testing.T) {
	root := initRepo(t)
	custom := filepath.Join(root, ".githooks")
	mustGit(t, root, "config", "core.hooksPath", custom)
	dir, err := HooksDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if dir != custom {
		t.Fatalf("core.hooksPath 未生效: %s", dir)
	}
	if _, err := InstallHooks(root, "/bin/vcf"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(custom, "pre-commit")); err != nil {
		t.Fatalf("钩子未安装到 core.hooksPath: %v", err)
	}
}

func TestHookScriptQuotesPathWithSpaces(t *testing.T) {
	s := hookScript("pre-commit", `C:\Program Files\vcf's dir\vcf.exe`)
	if !strings.Contains(s, HookMarker) {
		t.Fatal("脚本缺少归属标记")
	}
	if !strings.Contains(s, `'C:\Program Files\vcf'\''s dir\vcf.exe'`) {
		t.Fatalf("路径未正确转义:\n%s", s)
	}
}

// 端到端：真实 git commit 必须被已安装的钩子拦下。
func TestInstalledHookActuallyBlocksRealCommit(t *testing.T) {
	root := initRepo(t)
	// 测试二进制不是 vcf CLI，无法执行 hooks run；必须构建真实 CLI。
	bin := buildCLI(t)
	if _, err := InstallHooks(root, bin); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, root, "add", "a.txt")
	out, err := tryGit(t, root, "commit", "-m", "feat: direct on main")
	if err == nil {
		t.Fatalf("受保护分支上的真实提交未被拦截:\n%s", out)
	}
	if !strings.Contains(out, "protected") {
		t.Fatalf("拦截原因未透传给用户:\n%s", out)
	}
}
