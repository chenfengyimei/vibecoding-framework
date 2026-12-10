// Package git 是唯一的 Git 子进程出口。M1 仅含探测；治理与权限矩阵在 M4 扩展。
package git

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const defaultTimeout = 60 * time.Second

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
		return text, fmt.Errorf("git %s timed out", strings.Join(args, " "))
	}
	if err != nil {
		return text, fmt.Errorf("git %s: %w (%s)", strings.Join(args, " "), err, text)
	}
	return text, nil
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
