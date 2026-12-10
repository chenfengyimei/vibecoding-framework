package git

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// Add 暂存指定路径（禁止 -A）。
func Add(dir string, paths []string) error {
	if len(paths) == 0 {
		return fmt.Errorf("no paths to add")
	}
	args := append([]string{"add", "--"}, paths...)
	_, err := run(dir, defaultTimeout, args...)
	return err
}

// Commit 提交并返回新 HEAD SHA。
func Commit(dir, message string) (string, error) {
	if _, err := run(dir, defaultTimeout, "commit", "-m", message); err != nil {
		return "", err
	}
	return HeadCommit(dir)
}

// CreateBranch 基于 base 创建并切换分支（base 为空则用当前 HEAD）。
func CreateBranch(dir, branch, base string) error {
	args := []string{"switch", "-c", branch}
	if base != "" {
		args = append(args, base)
	}
	_, err := run(dir, defaultTimeout, args...)
	return err
}

// Checkout 切换已有分支。
func Checkout(dir, branch string) error {
	_, err := run(dir, defaultTimeout, "checkout", branch)
	return err
}

// BranchExists 判断本地分支是否存在。
func BranchExists(dir, branch string) bool {
	_, err := run(dir, defaultTimeout, "rev-parse", "--verify", branch)
	return err == nil
}

// RemoteExists 判断远程是否存在。
func RemoteExists(dir, remote string) bool {
	_, err := run(dir, defaultTimeout, "remote", "get-url", remote)
	return err == nil
}

// Push 推送分支（绝不 force）。
func Push(dir, remote, branch string) error {
	_, err := run(dir, defaultTimeout, "push", remote, branch)
	return err
}

// Fetch 拉取远程信息。
func Fetch(dir, remote string) error {
	_, err := run(dir, 300*time.Second, "fetch", remote)
	return err
}

// Merge 合并分支（--no-ff），冲突时返回错误。
func Merge(dir, branch string) error {
	_, err := run(dir, defaultTimeout, "merge", "--no-ff", branch)
	return err
}

// MergeAbort 安全终止未完成的 merge。
func MergeAbort(dir string) error {
	_, err := run(dir, defaultTimeout, "merge", "--abort")
	return err
}

// ConflictedFiles 返回冲突文件列表。
func ConflictedFiles(dir string) ([]string, error) {
	out, err := run(dir, defaultTimeout, "diff", "--name-only", "--diff-filter=U")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, l := range strings.Split(out, "\n") {
		if strings.TrimSpace(l) != "" {
			files = append(files, l)
		}
	}
	return files, nil
}

// WorktreeAdd 用官方 worktree 创建独立工作区与新分支。
func WorktreeAdd(dir, path, branch string) error {
	_, err := run(dir, defaultTimeout, "worktree", "add", "-b", branch, path)
	return err
}

// WorktreeAddExisting 在已存在的分支上创建 Worktree（git start 已建分支时复用）。
func WorktreeAddExisting(dir, path, branch string) error {
	_, err := run(dir, defaultTimeout, "worktree", "add", path, branch)
	return err
}

// StatusLines 返回 porcelain 状态行。
func StatusLines(dir string) ([]string, error) {
	out, err := run(dir, defaultTimeout, "status", "--porcelain")
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, l := range strings.Split(out, "\n") {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, l)
		}
	}
	return lines, nil
}

// ChangedFiles 返回逐文件变更清单（未跟踪目录展开为文件），相对 slash 路径。
// 提交白名单必须按文件判定，否则整目录 add 会绕过敏感文件过滤。
func ChangedFiles(dir string) ([]string, error) {
	out, err := runRaw(dir, defaultTimeout, "status", "--porcelain", "-z", "--untracked-files=all")
	if err != nil {
		return nil, err
	}
	fields := strings.Split(out, "\x00")
	var files []string
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if len(f) < 4 {
			continue
		}
		xy, p := f[:2], f[3:]
		if strings.ContainsAny(xy, "RC") {
			i++ // 重命名/复制的第二个字段是原路径。
		}
		if p != "" {
			files = append(files, filepath.ToSlash(p))
		}
	}
	return files, nil
}

// UncommittedTracked 返回已跟踪文件的未提交改动（不含未跟踪文件）。
// 只有已跟踪改动会被 checkout 覆盖；未跟踪文件由 git 自身保护。
func UncommittedTracked(dir string) ([]string, error) {
	out, err := runRaw(dir, defaultTimeout, "status", "--porcelain", "-z", "--untracked-files=no")
	if err != nil {
		return nil, err
	}
	fields := strings.Split(out, "\x00")
	var files []string
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if len(f) < 4 {
			continue
		}
		xy, p := f[:2], f[3:]
		if strings.ContainsAny(xy, "RC") {
			i++
		}
		if p != "" {
			files = append(files, filepath.ToSlash(p))
		}
	}
	return files, nil
}

// Behind 返回 HEAD 落后 remote/branch 的提交数。
func Behind(dir, branch, remote string) (int, error) {
	out, err := run(dir, defaultTimeout, "rev-list", "--count", "HEAD.."+remote+"/"+branch)
	if err != nil {
		return 0, err
	}
	var n int
	fmt.Sscanf(strings.TrimSpace(out), "%d", &n)
	return n, nil
}

// DeleteBranch 安全删除分支（-d 拒绝未合并）。
func DeleteBranch(dir, branch string) error {
	_, err := run(dir, defaultTimeout, "branch", "-d", branch)
	return err
}

// IsMerged 判断分支是否已合并入 target。
func IsMerged(dir, branch, target string) bool {
	out, err := run(dir, defaultTimeout, "branch", "--merged", target)
	if err != nil {
		return false
	}
	for _, l := range strings.Split(out, "\n") {
		if strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "* ")) == branch {
			return true
		}
	}
	return false
}
