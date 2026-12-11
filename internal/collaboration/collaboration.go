// Package collaboration 实现 S07 多 Agent 协作：共享锁、路径隔离、Integrator 门禁。
package collaboration

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/config"
	"github.com/chenfengyimei/vibecoding-framework/internal/efficiency"
	"github.com/chenfengyimei/vibecoding-framework/internal/git"
	"github.com/chenfengyimei/vibecoding-framework/internal/platform"
	"github.com/chenfengyimei/vibecoding-framework/internal/task"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

// SharedLockDir 返回跨 worktree 共享锁目录（Git common dir）；非仓库回退本地 runtime。
func SharedLockDir(root string) string { return workspace.LockDir(root) }

// Claim 获取共享锁与任务租约。他人持有未过期租约时拒绝。
// 同时占用一个并行 Agent 名额（agents.max_parallel），名额随租约到期自动回收。
func Claim(root, id, holder string, minutes int) (*task.Task, error) {
	cfg, _, err := config.Load(root)
	if err != nil {
		return nil, err
	}
	lock, err := platform.AcquireLock(SharedLockDir(root), "claim-"+id, holder, time.Duration(minutes)*time.Minute, 3*time.Second)
	if err != nil {
		return nil, fmt.Errorf("task lock busy: %w", err)
	}
	defer lock.Release()
	if err := efficiency.AcquireHolder(root, efficiency.ResourceAgent, cfg.Agents.MaxParallel, holder, time.Duration(minutes)*time.Minute); err != nil {
		return nil, err
	}
	t, err := task.AcquireLease(root, id, holder, minutes)
	if err != nil {
		efficiency.ReleaseHolder(root, efficiency.ResourceAgent, holder)
		return nil, err
	}
	efficiency.Record(root, efficiency.Event{Kind: efficiency.KindClaim, TaskID: id, Holder: holder})
	return t, nil
}

// Release 释放租约与并行 Agent 名额。
func Release(root, id, holder string) (*task.Task, error) {
	t, err := task.ReleaseLease(root, id, holder)
	if err != nil {
		return nil, err
	}
	efficiency.ReleaseHolder(root, efficiency.ResourceAgent, holder)
	return t, nil
}

// DisjointResult 是路径隔离检查结果。
type DisjointResult struct {
	Disjoint bool     `json:"disjoint"`
	Overlap  []string `json:"overlap"`
}

// CheckDisjoint 检查两个任务的归属路径是否不相交。
func CheckDisjoint(root, idA, idB string) (*DisjointResult, error) {
	a, err := task.Load(root, idA)
	if err != nil {
		return nil, err
	}
	b, err := task.Load(root, idB)
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	for _, p := range a.OwnedPaths {
		set[p] = true
	}
	var overlap []string
	for _, p := range b.OwnedPaths {
		if set[p] {
			overlap = append(overlap, p)
		}
	}
	sort.Strings(overlap)
	return &DisjointResult{Disjoint: len(overlap) == 0, Overlap: overlap}, nil
}

// SameFileConflicts 返回被多个任务声明的文件。
func SameFileConflicts(root string, ids []string) (map[string][]string, error) {
	owners := map[string][]string{}
	for _, id := range ids {
		t, err := task.Load(root, id)
		if err != nil {
			return nil, err
		}
		for _, p := range t.OwnedPaths {
			owners[p] = append(owners[p], id)
		}
	}
	conflicts := map[string][]string{}
	for p, ts := range owners {
		if len(ts) > 1 {
			conflicts[p] = ts
		}
	}
	return conflicts, nil
}

// IntegratorReport 是集成前门禁检查。
type IntegratorReport struct {
	TaskID           string `json:"task_id"`
	DependenciesDone bool   `json:"dependencies_done"`
	Pushed           bool   `json:"pushed"`
	Reviewed         bool   `json:"reviewed"`
	EvidenceValid    bool   `json:"evidence_valid"`
	Behind           int    `json:"behind"`
	Dirty            bool   `json:"dirty"`
	Allowed          bool   `json:"allowed"`
}

// IntegratorCheck 执行 SPEC §8.8 集成前检查。
func IntegratorCheck(root, id, target string) (*IntegratorReport, error) {
	t, err := task.Load(root, id)
	if err != nil {
		return nil, err
	}
	rep := &IntegratorReport{TaskID: id, DependenciesDone: true, EvidenceValid: len(t.TestEvidenceRefs) > 0 || t.TestLevel == "L0"}
	for _, dep := range t.Dependencies {
		d, err := task.Load(root, dep)
		if err != nil || d.Status != task.StatusDone {
			rep.DependenciesDone = false
		}
	}
	rep.Reviewed = t.Status == task.StatusReview || t.Status == task.StatusIntegrating || t.Status == task.StatusDone
	if git.RemoteExists(root, "origin") && t.Branch != "" {
		_ = git.Fetch(root, "origin")
		rep.Pushed = git.BranchExists(root, "origin/"+t.Branch)
		if target != "" {
			rep.Behind, _ = git.Behind(root, target, "origin")
		}
	}
	rep.Dirty = projectDirty(root)
	rep.Allowed = rep.DependenciesDone && rep.Reviewed && !rep.Dirty
	return rep, nil
}

// projectDirty 只判定项目源码未提交改动。框架状态由引擎写入（提交会把 SHA 回写
// task.json），若计入则任何检查点提交后门禁都永远为脏。
func projectDirty(root string) bool {
	if !git.IsRepo(root) {
		return false
	}
	files, err := git.UncommittedTracked(root)
	if err != nil {
		return true
	}
	for _, f := range files {
		if f == workspace.DirName || strings.HasPrefix(f, workspace.DirName+"/") || f == "AGENTS.md" {
			continue
		}
		return true
	}
	return false
}
