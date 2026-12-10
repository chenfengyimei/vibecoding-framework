// Package git 是唯一的 Git 子进程出口。M1 仅含探测；治理与权限矩阵在 M4 扩展。
package git

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// ErrGit 标记错误源自 Git 子进程。退出码分类必须据此判定，不能对错误文本搜 "git"：
// 项目路径含 "git"（如 github/）会把纯文件系统错误误判为 Git 失败。
var ErrGit = errors.New("git operation failed")

// defaultTimeout 是常规 Git 命令超时，可由 CLI 的 --timeout 覆盖。
var defaultTimeout = 60 * time.Second

// SetTimeout 设置常规 Git 命令超时；非正值忽略。fetch 另有更长的独立超时。
func SetTimeout(d time.Duration) {
	if d > 0 {
		defaultTimeout = d
	}
}

// run 在 dir 下执行 git，参数数组传递，净化环境，禁止交互提示。
func run(dir string, timeout time.Duration, args ...string) (string, error) {
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(osEnviron(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"LC_ALL=C",
	)
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if ctx.Err() == context.DeadlineExceeded {
		return text, fmt.Errorf("%w: git %s timed out", ErrGit, strings.Join(args, " "))
	}
	if err != nil {
		return text, fmt.Errorf("%w: git %s: %w (%s)", ErrGit, strings.Join(args, " "), err, text)
	}
	return text, nil
}

// runRaw 返回未裁剪的 stdout；porcelain -z 的首字段前导空格有语义，不能 TrimSpace。
func runRaw(dir string, timeout time.Duration, args ...string) (string, error) {
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(osEnviron(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"LC_ALL=C",
	)
	out, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return string(out), fmt.Errorf("%w: git %s timed out", ErrGit, strings.Join(args, " "))
	}
	if err != nil {
		return string(out), fmt.Errorf("%w: git %s: %w", ErrGit, strings.Join(args, " "), err)
	}
	return string(out), nil
}

// Version 返回 git 版本字符串；未安装时返回错误。
func Version() (string, error) {
	return run("", defaultTimeout, "--version")
}

// IsRepo 判断 dir 是否位于 Git 仓库内。
func IsRepo(dir string) bool {
	_, err := run(dir, defaultTimeout, "rev-parse", "--is-inside-work-tree")
	return err == nil
}

// CurrentBranch 返回当前分支名。未出生分支用 symbolic-ref；detached 回退 rev-parse。
func CurrentBranch(dir string) (string, error) {
	if b, err := run(dir, defaultTimeout, "symbolic-ref", "--short", "HEAD"); err == nil {
		return b, nil
	}
	return run(dir, defaultTimeout, "rev-parse", "--abbrev-ref", "HEAD")
}

// Init 在 dir 初始化仓库并指定初始分支。仅在明确授权下调用。
func Init(dir, branch string) error {
	if branch == "" {
		branch = "main"
	}
	_, err := run(dir, defaultTimeout, "init", "-b", branch)
	return err
}

// ListFiles 返回尊重 .gitignore 的文件列表（已跟踪 + 未跟踪但未被排除），相对 slash 路径。
func ListFiles(dir string) ([]string, error) {
	out, err := run(dir, defaultTimeout, "ls-files", "--cached", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, p := range strings.Split(out, "\x00") {
		if p != "" {
			files = append(files, p)
		}
	}
	return files, nil
}

// HeadCommit 返回当前 HEAD 提交 SHA；无提交时返回空字符串与 nil。
func HeadCommit(dir string) (string, error) {
	out, err := run(dir, defaultTimeout, "rev-parse", "HEAD")
	if err != nil {
		return "", nil
	}
	return out, nil
}

// IsDirty 判断工作区是否存在未提交修改。
func IsDirty(dir string) (bool, error) {
	out, err := run(dir, defaultTimeout, "status", "--porcelain")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}

// CommonDir 返回 Git common directory（worktree 共享锁位置）。
func CommonDir(dir string) (string, error) {
	return run(dir, defaultTimeout, "rev-parse", "--git-common-dir")
}
