package task

import (
	"os"
	"path/filepath"

	"github.com/chenfengyimei/vibecoding-framework/internal/git"
)

// ResumeInfo 是会话恢复所需的状态核对结果。
type ResumeInfo struct {
	Task             *Task  `json:"task"`
	CheckpointExists bool   `json:"checkpoint_exists"`
	CurrentBranch    string `json:"current_branch,omitempty"`
	BranchMatch      bool   `json:"branch_match"`
	Dirty            bool   `json:"dirty"`
	HeadCommit       string `json:"head_commit,omitempty"`
}

// Resume 读取任务与检查点，并核对当前 Git 状态（SPEC §7.6）。
func Resume(root, id string) (*ResumeInfo, error) {
	t, err := Load(root, id)
	if err != nil {
		return nil, err
	}
	info := &ResumeInfo{Task: t, BranchMatch: true}
	if _, err := os.Stat(filepath.Join(taskDir(root, id), "CHECKPOINT.md")); err == nil {
		info.CheckpointExists = true
	}
	if git.IsRepo(root) {
		info.CurrentBranch, _ = git.CurrentBranch(root)
		info.HeadCommit, _ = git.HeadCommit(root)
		info.Dirty, _ = git.IsDirty(root)
		if t.Branch != "" && t.Branch != info.CurrentBranch {
			info.BranchMatch = false
		}
	}
	return info, nil
}
