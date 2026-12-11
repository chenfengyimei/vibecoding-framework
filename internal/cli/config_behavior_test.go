package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// gitIdentity 在仓库内设置提交身份。测试不得依赖机器上的全局 git 配置：
// CI 机器可能没有 user.name/user.email，届时 gitgov.Commit 会失败，
// 表现为"没东西可推"或"工作区永远脏"，而不是直白的身份错误。
func gitIdentity(t *testing.T, dir string) {
	t.Helper()
	gitRun(t, dir, "config", "user.email", "t@example.com")
	gitRun(t, dir, "config", "user.name", "t")
}

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	if !gitOK(dir, args...) {
		t.Fatalf("git %s failed", strings.Join(args, " "))
	}
}

func gitOK(dir string, args ...string) bool {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t",
		"GIT_TERMINAL_PROMPT=0", "LC_ALL=C",
	)
	return cmd.Run() == nil
}

func minutesBetween(t *testing.T, from, to string) int {
	t.Helper()
	a, err := time.Parse(time.RFC3339, from)
	if err != nil {
		t.Fatalf("parse %q: %v", from, err)
	}
	b, err := time.Parse(time.RFC3339, to)
	if err != nil {
		t.Fatalf("parse %q: %v", to, err)
	}
	return int(b.Sub(a).Round(time.Minute).Minutes())
}

// 配置键必须真的驱动行为。此前 tasks/agents/efficiency/testing 多数键可设置、
// 会校验、会落盘，却没有任何代码读取——本文件逐项钉住"设置后行为改变"。

func TestTasksDefaultLevelDrivesTaskNew(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--json")
	runJSON(t, "config", "set", "--key", "tasks.default_level", "--value", "deep", "--project", root, "--json")

	r, code := runJSON(t, "task", "new", "--title", "x", "--project", root, "--json")
	if code != ExitOK {
		t.Fatalf("task new failed: %+v", r)
	}
	if r.Details["level"] != "deep" {
		t.Fatalf("tasks.default_level 未生效，level=%v", r.Details["level"])
	}

	r, _ = runJSON(t, "task", "new", "--title", "y", "--level", "quick", "--project", root, "--json")
	if r.Details["level"] != "quick" {
		t.Fatalf("显式 --level 应覆盖配置，level=%v", r.Details["level"])
	}
}

func TestTasksLeaseMinutesDrivesLease(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--json")
	runJSON(t, "config", "set", "--key", "tasks.lease_minutes", "--value", "7", "--project", root, "--json")
	r, _ := runJSON(t, "task", "new", "--title", "x", "--project", root, "--json")
	id := r.TaskID

	r, code := runJSON(t, "lease", "acquire", "--id", id, "--holder", "a", "--project", root, "--json")
	if code != ExitOK {
		t.Fatalf("lease acquire failed: %+v", r)
	}
	expires, _ := r.Details["expires_at"].(string)
	heartbeat, _ := r.Details["heartbeat_at"].(string)
	if expires == "" || heartbeat == "" {
		t.Fatalf("租约字段缺失: %+v", r.Details)
	}
	if span := minutesBetween(t, heartbeat, expires); span != 7 {
		t.Fatalf("tasks.lease_minutes=7 未生效，实际 %d 分钟", span)
	}

	r, _ = runJSON(t, "lease", "renew", "--id", id, "--holder", "a", "--minutes", "20", "--project", root, "--json")
	if span := minutesBetween(t, r.Details["heartbeat_at"].(string), r.Details["expires_at"].(string)); span != 20 {
		t.Fatalf("显式 --minutes 应覆盖配置，实际 %d", span)
	}
}

func TestGitEnabledFalseBlocksGovernance(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--git-init", "--json")
	runJSON(t, "config", "set", "--key", "git.enabled", "--value", "false", "--project", root, "--json")

	r, code := runJSON(t, "git", "start", "--task", "T", "--project", root, "--json")
	if code != 3 {
		t.Fatalf("git.enabled=false 应拒绝治理操作，code=%d r=%+v", code, r)
	}
	if _, code = runJSON(t, "git", "status", "--project", root, "--json"); code != ExitOK {
		t.Fatal("只读 status 不应被 git.enabled 阻断")
	}
}

func TestWorktreePolicyReuseBlocksWorktree(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--git-init", "--json")
	runJSON(t, "config", "set", "--key", "git.worktree_policy", "--value", "reuse", "--project", root, "--json")
	r, _ := runJSON(t, "task", "new", "--title", "x", "--project", root, "--json")

	_, code := runJSON(t, "git", "worktree", "--task", r.TaskID, "--project", root, "--json")
	if code != 3 {
		t.Fatalf("worktree_policy=reuse 应拒绝创建，code=%d", code)
	}
}

// 枚举必须与 resources/schemas/config.schema.json 一致，不能另立一套取值。
func TestWorktreePolicyEnumMatchesSchema(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--json")
	for _, v := range []string{"auto", "reuse", "isolated"} {
		runJSON(t, "config", "set", "--key", "git.worktree_policy", "--value", v, "--project", root, "--json")
		if _, code := runJSON(t, "validate", "config", "--project", root, "--json"); code != ExitOK {
			t.Fatalf("Schema 声明的取值 %q 被 Go 校验拒绝", v)
		}
	}
	runJSON(t, "config", "set", "--key", "git.worktree_policy", "--value", "sometimes", "--project", root, "--json")
	if _, code := runJSON(t, "validate", "config", "--project", root, "--json"); code != 9 {
		t.Fatalf("非法 worktree_policy 应验证失败(9)，code=%d", code)
	}
}

// require_disjoint_paths 是隔离底线，只能收紧不能关闭。
func TestRequireDisjointPathsCannotBeDisabled(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--json")
	r, _ := runJSON(t, "config", "set", "--key", "agents.require_disjoint_paths", "--value", "false", "--project", root, "--json")
	warnings, _ := r.Details["warnings"].([]any)
	if len(warnings) == 0 {
		t.Fatal("关闭隔离底线应产生收紧警告")
	}
	r, _ = runJSON(t, "config", "get", "--key", "agents.require_disjoint_paths", "--project", root, "--json")
	if r.Details["value"] != true {
		t.Fatalf("隔离底线被放宽: %v", r.Details["value"])
	}
}

func TestRunAfterChangeBatchRequiresTask(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--json")

	_, code := runJSON(t, "test", "run", "--command", "echo ok", "--project", root, "--json")
	if code != ExitUsage {
		t.Fatalf("批量模式下无 --task 应拒绝，code=%d", code)
	}
	runJSON(t, "config", "set", "--key", "testing.run_after_change_batch", "--value", "false", "--project", root, "--json")
	if _, code := runJSON(t, "test", "run", "--command", "echo ok", "--project", root, "--json"); code != ExitOK {
		t.Fatalf("关闭批量模式后应允许临时测试，code=%d", code)
	}
}

func TestEfficiencyReportCountsRealToolCalls(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--json")
	runJSON(t, "task", "new", "--title", "x", "--project", root, "--json")

	r, code := runJSON(t, "efficiency", "report", "--project", root, "--json")
	if code != ExitOK {
		t.Fatalf("efficiency report failed: %+v", r)
	}
	calls, _ := r.Details["tool_calls"].(float64)
	if calls < 2 {
		t.Fatalf("工具调用未被计数: %v", r.Details["tool_calls"])
	}
	if _, ok := r.Details["bottlenecks"]; !ok {
		t.Fatal("报告缺少瓶颈字段")
	}
}

func TestEfficiencyResourcesReflectConfig(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--json")
	runJSON(t, "config", "set", "--key", "efficiency.max_parallel_builds", "--value", "3", "--project", root, "--json")
	r, code := runJSON(t, "efficiency", "resources", "--project", root, "--json")
	if code != ExitOK {
		t.Fatalf("resources failed: %+v", r)
	}
	if r.Details["builds_max_parallel"] != float64(3) {
		t.Fatalf("并发上限未反映配置: %v", r.Details["builds_max_parallel"])
	}
}

func TestEfficiencyWriteAppendsToReport(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--json")
	r, _ := runJSON(t, "task", "new", "--title", "x", "--level", "deep", "--project", root, "--json")
	id := r.TaskID
	report := filepath.Join(root, ".vibecoding", "state", "tasks", id, "REPORT.md")
	before, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}

	if _, code := runJSON(t, "efficiency", "report", "--task", id, "--write", "--project", root, "--json"); code != ExitOK {
		t.Fatal("write failed")
	}
	after, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) <= len(before) {
		t.Fatal("报告未被追加")
	}
	if string(after[:len(before)]) != string(before) {
		t.Fatal("原有报告内容被覆盖")
	}
}

// lease 与 collab claim 都建立所有权，必须共用同一份名额；
// 否则换用 lease acquire 就能绕过 agents.max_parallel。
func TestAgentQuotaSharedAcrossLeaseAndClaim(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--json")
	runJSON(t, "config", "set", "--key", "agents.max_parallel", "--value", "1", "--project", root, "--json")

	newTask := func(title string) string {
		r, _ := runJSON(t, "task", "new", "--title", title, "--project", root, "--json")
		return r.TaskID
	}
	a, b, c := newTask("a"), newTask("b"), newTask("c")

	if _, code := runJSON(t, "lease", "acquire", "--id", a, "--holder", "codex", "--project", root, "--json"); code != ExitOK {
		t.Fatal("首个持有者应获取成功")
	}
	if _, code := runJSON(t, "collab", "claim", "--task", b, "--holder", "dsh", "--project", root, "--json"); code != 8 {
		t.Fatalf("collab claim 应受 lease 已占名额限制，code=%d", code)
	}
	if _, code := runJSON(t, "lease", "acquire", "--id", c, "--holder", "third", "--project", root, "--json"); code != 8 {
		t.Fatalf("lease acquire 之间也应受限，code=%d", code)
	}
	// 同一持有者续期不额外占名额。
	if _, code := runJSON(t, "lease", "renew", "--id", a, "--holder", "codex", "--project", root, "--json"); code != ExitOK {
		t.Fatal("同一持有者续期应放行")
	}
	if _, code := runJSON(t, "lease", "release", "--id", a, "--holder", "codex", "--project", root, "--json"); code != ExitOK {
		t.Fatal("release failed")
	}
	if _, code := runJSON(t, "collab", "claim", "--task", b, "--holder", "dsh", "--project", root, "--json"); code != ExitOK {
		t.Fatal("归还名额后应可认领")
	}
}

// C03 tasks.checkpoint_on_phase_end：阶段收尾自动写检查点，关闭后不写。
func TestCheckpointOnPhaseEndDrivesTransition(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--json")
	advance := func(id string, to ...string) map[string]any {
		var last map[string]any
		for _, s := range to {
			r, code := runJSON(t, "task", "transition", "--id", id, "--to", s, "--project", root, "--json")
			if code != ExitOK {
				t.Fatalf("transition to %s failed: %+v", s, r)
			}
			last = r.Details
		}
		return last
	}
	chain := []string{"ANALYZING", "PLANNED", "READY", "IN_PROGRESS", "VALIDATING"}

	r, _ := runJSON(t, "task", "new", "--title", "on", "--project", root, "--json")
	d := advance(r.TaskID, chain...)
	if d["last_checkpoint"] != "CHECKPOINT.md" {
		t.Fatalf("checkpoint_on_phase_end=true 未写检查点: %v", d["last_checkpoint"])
	}

	runJSON(t, "config", "set", "--key", "tasks.checkpoint_on_phase_end", "--value", "false", "--project", root, "--json")
	r2, _ := runJSON(t, "task", "new", "--title", "off", "--project", root, "--json")
	d2 := advance(r2.TaskID, chain...)
	if d2["last_checkpoint"] == "CHECKPOINT.md" {
		t.Fatal("checkpoint_on_phase_end=false 仍写了检查点")
	}
}

// efficiency.incremental_project_scan=false 必须强制全量，不复用增量结果。
func TestIncrementalProjectScanConfigForcesFull(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--json")
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module demo\n\ngo 1.23\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runJSON(t, "scan", "--project", root, "--json")

	runJSON(t, "config", "set", "--key", "efficiency.incremental_project_scan", "--value", "false", "--project", root, "--json")
	r, code := runJSON(t, "scan", "--project", root, "--json")
	if code != ExitOK {
		t.Fatalf("scan failed: %+v", r)
	}
	if r.Details["reused"] != false {
		t.Fatalf("incremental_project_scan=false 仍复用了增量结果: %v", r.Details["reused"])
	}

	runJSON(t, "config", "set", "--key", "efficiency.incremental_project_scan", "--value", "true", "--project", root, "--json")
	r, _ = runJSON(t, "scan", "--project", root, "--json")
	if r.Details["reused"] != true {
		t.Fatalf("incremental_project_scan=true 未复用增量结果: %v", r.Details["reused"])
	}
}

// git.auto_push_task_branches：提交后自动推送；关闭后不推送。
func TestAutoPushTaskBranchesDrivesCommit(t *testing.T) {
	root := t.TempDir()
	remote := filepath.Join(t.TempDir(), "remote.git")
	gitRun(t, "", "init", "--bare", "-b", "main", remote)
	runJSON(t, "init", "--project", root, "--git-init", "--json")
	gitIdentity(t, root)
	gitRun(t, root, "remote", "add", "origin", remote)
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "add", "a.txt")
	gitRun(t, root, "commit", "-m", "chore: seed")
	gitRun(t, root, "push", "-u", "origin", "main")

	r, _ := runJSON(t, "task", "new", "--title", "push", "--paths", "b.txt", "--project", root, "--json")
	id := r.TaskID
	runJSON(t, "git", "start", "--task", id, "--project", root, "--json")
	branch := "vcf/" + strings.ToLower(id)
	if err := os.WriteFile(filepath.Join(root, "b.txt"), []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	runJSON(t, "config", "set", "--key", "git.auto_push_task_branches", "--value", "false", "--project", root, "--json")
	c, code := runJSON(t, "git", "commit", "--task", id, "--message", "feat: b", "--project", root, "--json")
	if code != ExitOK {
		t.Fatalf("commit failed: %+v", c)
	}
	if c.Details["pushed"] == true {
		t.Fatal("auto_push=false 仍自动推送")
	}
	if gitOK(remote, "show-ref", "--verify", "--quiet", "refs/heads/"+branch) {
		t.Fatal("auto_push=false 时远程分支已被创建")
	}

	if err := os.WriteFile(filepath.Join(root, "b.txt"), []byte("b2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runJSON(t, "config", "set", "--key", "git.auto_push_task_branches", "--value", "true", "--project", root, "--json")
	c, code = runJSON(t, "git", "commit", "--task", id, "--message", "feat: b2", "--project", root, "--json")
	if code != ExitOK {
		t.Fatalf("second commit failed: %+v", c)
	}
	if c.Details["pushed"] != true {
		t.Fatalf("auto_push=true 未自动推送: %v", c.Details)
	}
	gitRun(t, remote, "show-ref", "--verify", "refs/heads/"+branch)
}

// git.auto_integrate：门禁通过后是否自动合并。关闭时只出裁决。
func TestAutoIntegrateDrivesIntegrator(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--git-init", "--json")
	gitIdentity(t, root)
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "add", "a.txt")
	gitRun(t, root, "commit", "-m", "chore: seed")

	r, _ := runJSON(t, "task", "new", "--title", "int", "--paths", "b.txt", "--test-level", "L0", "--project", root, "--json")
	id := r.TaskID
	runJSON(t, "task", "checkpoint", "--id", id, "--test-level", "L0", "--project", root, "--json")
	runJSON(t, "git", "start", "--task", id, "--project", root, "--json")
	if err := os.WriteFile(filepath.Join(root, "b.txt"), []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runJSON(t, "config", "set", "--key", "git.auto_push_task_branches", "--value", "false", "--project", root, "--json")
	if c, code := runJSON(t, "git", "commit", "--task", id, "--message", "feat: b", "--project", root, "--json"); code != ExitOK {
		t.Fatalf("commit failed: %+v", c)
	}
	for _, s := range []string{"ANALYZING", "PLANNED", "READY", "IN_PROGRESS", "VALIDATING", "REVIEW"} {
		if _, code := runJSON(t, "task", "transition", "--id", id, "--to", s, "--project", root, "--json"); code != ExitOK {
			t.Fatalf("transition %s failed", s)
		}
	}

	runJSON(t, "config", "set", "--key", "git.auto_integrate", "--value", "false", "--project", root, "--json")
	g, code := runJSON(t, "collab", "integrator", "--task", id, "--target", "main", "--project", root, "--json")
	if code != ExitOK {
		t.Fatalf("门禁应通过: %+v", g)
	}
	if g.Details["integrated"] == true {
		t.Fatal("auto_integrate=false 仍自动合并")
	}

	runJSON(t, "config", "set", "--key", "git.auto_integrate", "--value", "true", "--project", root, "--json")
	g, code = runJSON(t, "collab", "integrator", "--task", id, "--target", "main", "--project", root, "--json")
	if code != ExitOK || g.Details["integrated"] != true {
		t.Fatalf("auto_integrate=true 未自动合并: code=%d %+v", code, g.Details)
	}
}

// GV01 记为待办不能变成永久掩盖：装好钩子后必须转为机器通过。
func TestGovernanceHooksCaseClearsAfterInstall(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--git-init", "--json")

	gv01 := func() map[string]any {
		r, _ := runJSON(t, "acceptance", "--suite", "governance", "--project", root, "--json")
		cases, _ := r.Details["cases"].([]any)
		for _, c := range cases {
			cm, _ := c.(map[string]any)
			if cm["id"] == "GV01" {
				return cm
			}
		}
		t.Fatal("governance 套件缺少 GV01")
		return nil
	}
	if before := gv01(); before["manual"] != true {
		t.Fatalf("未安装钩子时 GV01 应为待办: %v", before)
	}
	if _, code := runJSON(t, "hooks", "install", "--project", root, "--json"); code != ExitOK {
		t.Fatal("hooks install failed")
	}
	after := gv01()
	if after["ok"] != true || after["manual"] == true {
		t.Fatalf("安装钩子后 GV01 应机器通过: %v", after)
	}
}

func TestSecurityGuardOpsConsultConfig(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--json")

	if _, code := runJSON(t, "guard", "check", "--op", "add-dependency", "--project", root, "--json"); code != 6 {
		t.Fatal("默认应拒绝新增依赖")
	}
	runJSON(t, "config", "set", "--key", "security.allow_dependency_additions", "--value", "true", "--project", root, "--json")
	if _, code := runJSON(t, "guard", "check", "--op", "add-dependency", "--project", root, "--json"); code != ExitOK {
		t.Fatal("allow_dependency_additions=true 后应放行")
	}

	// 生产命令与外部发布是硬底线，配置置 true 也必须被钳回。
	runJSON(t, "config", "set", "--key", "security.allow_production_commands", "--value", "true", "--project", root, "--json")
	if _, code := runJSON(t, "guard", "check", "--op", "production-command", "--project", root, "--json"); code != 6 {
		t.Fatal("生产命令底线被放宽")
	}
	runJSON(t, "config", "set", "--key", "security.allow_external_publish", "--value", "true", "--project", root, "--json")
	if _, code := runJSON(t, "guard", "check", "--op", "external-publish", "--project", root, "--json"); code != 6 {
		t.Fatal("外部发布底线被放宽")
	}
}
