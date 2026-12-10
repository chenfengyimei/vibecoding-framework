// Package gitgov 实现 S04 Git 治理编排（任务感知），调用 internal/git 底层封装。
package gitgov

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/config"
	"github.com/chenfengyimei/vibecoding-framework/internal/git"
	"github.com/chenfengyimei/vibecoding-framework/internal/persistence"
	"github.com/chenfengyimei/vibecoding-framework/internal/security"
	"github.com/chenfengyimei/vibecoding-framework/internal/task"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

// caseInsensitiveFS 标记默认不区分路径大小写的平台。
var caseInsensitiveFS = runtime.GOOS == "windows" || runtime.GOOS == "darwin"

// ConflictReport 是集成冲突报告。
type ConflictReport struct {
	TaskID     string   `json:"task_id"`
	Target     string   `json:"target"`
	Files      []string `json:"files"`
	At         string   `json:"at"`
	NeedsHuman bool     `json:"needs_human"`
}

func journalPath(root, id string) string {
	return filepath.Join(workspace.Root(root), "runtime", "temporary", id+".journal.json")
}

func writeJournal(root, id, op string) {
	_ = persistence.WriteJSON(journalPath(root, id), map[string]any{
		"task_id": id, "op": op, "at": time.Now().UTC().Format(time.RFC3339),
	}, 0o644)
}

func clearJournal(root, id string) { _ = os.Remove(journalPath(root, id)) }

func defaultBase(root string) string {
	for _, ref := range []string{"origin/main", "origin/master"} {
		if git.BranchExists(root, ref) {
			return strings.TrimPrefix(ref, "origin/")
		}
	}
	b, _ := git.CurrentBranch(root)
	return b
}

func branchName(cfg config.Config, id, slug string) string {
	s := strings.ToLower(id)
	if slug != "" {
		s += "-" + slug
	}
	return cfg.Git.BranchPrefix + "/" + s
}

// Start 创建任务分支并记录基础信息。
func Start(root, id, baseBranch, slug string) (*task.Task, error) {
	t, err := task.Load(root, id)
	if err != nil {
		return nil, err
	}
	cfg, _, err := config.Load(root)
	if err != nil {
		return nil, err
	}
	if baseBranch == "" {
		baseBranch = defaultBase(root)
	}
	branch := branchName(cfg, id, slug)
	writeJournal(root, id, "start")
	if err := git.CreateBranch(root, branch, baseBranch); err != nil {
		return nil, err
	}
	t.Branch = branch
	t.BaseBranch = baseBranch
	t.BaseCommit, _ = git.HeadCommit(root)
	t.TargetBranch = baseBranch
	t.Rev++
	t.UpdatedAt = time.Now().UTC()
	if err := task.Save(root, t, t.Rev-1); err != nil {
		return nil, err
	}
	clearJournal(root, id)
	return t, nil
}

// Preflight 检查执行前置条件。
func Preflight(root, id string) (map[string]any, error) {
	t, err := task.Load(root, id)
	if err != nil {
		return nil, err
	}
	dirty, _ := git.IsDirty(root)
	branch, _ := git.CurrentBranch(root)
	return map[string]any{
		"repo":          git.IsRepo(root),
		"branch":        branch,
		"branch_match":  t.Branch == "" || t.Branch == branch,
		"dirty":         dirty,
		"remote_origin": git.RemoteExists(root, "origin"),
	}, nil
}

// owns 判断变更文件是否落在归属白名单内：支持文件精确匹配与目录前缀。
// 分隔符统一为 slash；大小写只在默认不区分大小写的平台上放宽。
func owns(owned []string, changed string) bool {
	c := filepath.ToSlash(changed)
	for _, o := range owned {
		o = filepath.ToSlash(strings.TrimSpace(o))
		if o == "" {
			continue
		}
		o = strings.TrimSuffix(o, "/")
		if o == c || strings.HasPrefix(c, o+"/") {
			return true
		}
		if caseInsensitiveFS && (strings.EqualFold(o, c) || strings.HasPrefix(strings.ToLower(c), strings.ToLower(o)+"/")) {
			return true
		}
	}
	return false
}

// Commit 只提交任务归属且已修改的文件，排除敏感文件。
func Commit(root, id, message string, ownedPaths []string) (string, error) {
	t, err := task.Load(root, id)
	if err != nil {
		return "", err
	}
	if len(ownedPaths) == 0 {
		ownedPaths = t.OwnedPaths
	}
	changed, err := git.ChangedFiles(root)
	if err != nil {
		return "", err
	}
	var stage []string
	for _, p := range changed {
		if owns(ownedPaths, p) && !security.IsSensitivePath(p) {
			stage = append(stage, p)
		}
	}
	sort.Strings(stage)
	if len(stage) == 0 {
		return "", fmt.Errorf("nothing to commit within owned paths")
	}
	writeJournal(root, id, "commit")
	if err := git.Add(root, stage); err != nil {
		return "", err
	}
	msg := message
	if !strings.Contains(msg, "["+id+"]") {
		msg = strings.TrimSpace(msg) + " [" + id + "]"
	}
	sha, err := git.Commit(root, msg)
	if err != nil {
		return "", err
	}
	t.Commits = append(t.Commits, sha)
	t.Rev++
	t.UpdatedAt = time.Now().UTC()
	if err := task.Save(root, t, t.Rev-1); err != nil {
		return sha, err
	}
	clearJournal(root, id)
	return sha, nil
}

// Push 推送任务分支；失败保留本地提交。无远程时报告。
func Push(root, id string) error {
	t, err := task.Load(root, id)
	if err != nil {
		return err
	}
	cfg, _, err := config.Load(root)
	if err != nil {
		return err
	}
	if t.Branch == "" {
		return fmt.Errorf("task has no branch")
	}
	if git.IsProtected(t.Branch, cfg) {
		return git.EnsureAllowed("push-protected", cfg)
	}
	if !git.RemoteExists(root, "origin") {
		return fmt.Errorf("no origin remote; continue local development")
	}
	writeJournal(root, id, "push")
	err = git.Push(root, "origin", t.Branch)
	clearJournal(root, id)
	return err
}

// Sync 拉取并安全同步落后提交。
func Sync(root, id string) (int, error) {
	t, err := task.Load(root, id)
	if err != nil {
		return 0, err
	}
	if !git.RemoteExists(root, "origin") {
		return 0, fmt.Errorf("no origin remote")
	}
	if err := git.Fetch(root, "origin"); err != nil {
		return 0, err
	}
	behind, _ := git.Behind(root, t.Branch, "origin")
	if behind > 0 {
		if err := git.Merge(root, "origin/"+t.Branch); err != nil {
			return behind, err
		}
	}
	return behind, nil
}

// Integrate 将任务分支合并入目标分支；冲突时生成报告并安全终止。
func Integrate(root, id, target string) (*ConflictReport, error) {
	t, err := task.Load(root, id)
	if err != nil {
		return nil, err
	}
	if target == "" {
		target = t.TargetBranch
	}
	if err := commitEngineState(root, id); err != nil {
		return nil, err
	}
	writeJournal(root, id, "integrate")
	if err := git.Checkout(root, target); err != nil {
		clearJournal(root, id)
		return nil, err
	}
	if err := git.Merge(root, t.Branch); err != nil {
		files, _ := git.ConflictedFiles(root)
		report := &ConflictReport{
			TaskID: id, Target: target, Files: files,
			At: time.Now().UTC().Format(time.RFC3339), NeedsHuman: true,
		}
		writeConflictReport(root, report)
		_ = git.MergeAbort(root)
		_ = git.Checkout(root, t.Branch)
		clearJournal(root, id)
		return report, fmt.Errorf("merge conflict; report generated")
	}
	clearJournal(root, id)
	return nil, nil
}

// commitEngineState 在切换分支前提交引擎写回的框架状态。
// 检查点提交会把 SHA 写回 task.json，留着它会阻止 checkout；只提交 .vibecoding/。
// 已跟踪的项目源码改动会被 checkout 覆盖，原样报错；未跟踪文件由 git 保护，不阻断也不提交。
func commitEngineState(root, id string) error {
	files, err := git.UncommittedTracked(root)
	if err != nil {
		return err
	}
	var state []string
	for _, f := range files {
		if f == workspace.DirName || strings.HasPrefix(f, workspace.DirName+"/") {
			if !security.IsSensitivePath(f) {
				state = append(state, f)
			}
			continue
		}
		// AGENTS.md 共同管理：不提交、也不阻断；切换分支若会覆盖它，git 自身会拒绝。
		if f == "AGENTS.md" {
			continue
		}
		return fmt.Errorf("uncommitted project changes block integrate: %s", f)
	}
	if len(state) == 0 {
		return nil
	}
	sort.Strings(state)
	if err := git.Add(root, state); err != nil {
		return err
	}
	_, err = git.Commit(root, "chore(state): checkpoint bookkeeping ["+id+"]")
	return err
}

func writeConflictReport(root string, r *ConflictReport) {
	dir := filepath.Join(workspace.Root(root), "state", "integrations")
	var b strings.Builder
	fmt.Fprintf(&b, "# Conflict Report\n\n- Task: %s\n- Target: %s\n- At: %s\n- Needs human: %v\n\n## Files\n\n", r.TaskID, r.Target, r.At, r.NeedsHuman)
	for _, f := range r.Files {
		fmt.Fprintf(&b, "- %s\n", f)
	}
	b.WriteString("\n## 建议\n\n分析双方修改目的与共同祖先；无法明确判断时等待人工决定。原任务分支已保留。\n")
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, r.TaskID+"-conflict.md"), []byte(b.String()), 0o644)
}

// Recover 依 journal 复原未完成操作。
func Recover(root, id string) (string, error) {
	var j map[string]any
	if err := persistence.ReadJSON(journalPath(root, id), &j); err != nil {
		return "no pending journal", nil
	}
	op, _ := j["op"].(string)
	if op == "integrate" {
		_ = git.MergeAbort(root)
	}
	clearJournal(root, id)
	return "recovered " + op, nil
}

// Cleanup 清理已合并分支；默认保留（不删除）。
func Cleanup(root, id string) (string, error) {
	t, err := task.Load(root, id)
	if err != nil {
		return "", err
	}
	cfg, _, err := config.Load(root)
	if err != nil {
		return "", err
	}
	target := t.TargetBranch
	if target == "" {
		target = defaultBase(root)
	}
	if !git.IsMerged(root, t.Branch, target) {
		return "", fmt.Errorf("branch %s not merged; deletion blocked", t.Branch)
	}
	if !cfg.Git.DeleteMergedBranches {
		return "merged branch retained by policy", nil
	}
	if err := git.DeleteBranch(root, t.Branch); err != nil {
		return "", err
	}
	return "deleted merged branch " + t.Branch, nil
}

// Worktree 创建独立工作区。
func Worktree(root, id, slug string) (string, error) {
	t, err := task.Load(root, id)
	if err != nil {
		return "", err
	}
	cfg, _, err := config.Load(root)
	if err != nil {
		return "", err
	}
	repo := filepath.Base(root)
	path := filepath.Join(filepath.Dir(root), ".vibecoding-worktrees", repo, id)
	branch := t.Branch
	if branch == "" {
		branch = branchName(cfg, id, slug)
	}
	if git.BranchExists(root, branch) {
		if err := git.WorktreeAddExisting(root, path, branch); err != nil {
			return "", err
		}
	} else if err := git.WorktreeAdd(root, path, branch); err != nil {
		return "", err
	}
	t.WorktreePath = path
	if t.Branch == "" {
		t.Branch = branch
	}
	t.Rev++
	t.UpdatedAt = time.Now().UTC()
	if err := task.Save(root, t, t.Rev-1); err != nil {
		return path, err
	}
	return path, nil
}
