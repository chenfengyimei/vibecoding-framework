package git

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/chenfengyimei/vibecoding-framework/internal/config"
	"github.com/chenfengyimei/vibecoding-framework/internal/platform"
	"github.com/chenfengyimei/vibecoding-framework/internal/security"
)

// HookMarker 标识 VCF 拥有的钩子。卸载只删除带此标记的文件，绝不动用户自有钩子。
const HookMarker = "VCF:HOOK"

// HookNames 是 VCF 安装的钩子。逻辑在 Go 侧（RunHook），钩子文件只是薄壳，
// 这样门禁可被单元测试覆盖，而不是只能靠真实 git 操作间接验证。
var HookNames = []string{"pre-commit", "commit-msg", "pre-push"}

// HookState 描述单个钩子的归属。
type HookState struct {
	Name  string `json:"name"`
	State string `json:"state"` // absent | vcf | foreign
	Path  string `json:"path"`
}

// HookReport 是安装/卸载结果。
type HookReport struct {
	Dir     string      `json:"dir"`
	Hooks   []HookState `json:"hooks"`
	Skipped []string    `json:"skipped,omitempty"`
	Note    string      `json:"note,omitempty"`
}

// ConfigGet 读取本地 git 配置项；未设置返回空串。
func ConfigGet(dir, key string) string {
	out, err := run(dir, defaultTimeout, "config", "--get", key)
	if err != nil {
		return ""
	}
	return out
}

// HooksDir 返回生效的钩子目录。core.hooksPath 优先，其次 common dir/hooks，
// 使同一仓库的多个 worktree 共享同一套门禁。
func HooksDir(root string) (string, error) {
	if p := ConfigGet(root, "core.hooksPath"); p != "" {
		if !filepath.IsAbs(p) {
			p = filepath.Join(root, p)
		}
		return p, nil
	}
	cd, err := CommonDir(root)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(cd) {
		cd = filepath.Join(root, cd)
	}
	return filepath.Join(cd, "hooks"), nil
}

// HookStatus 报告每个钩子的归属，不修改任何文件。
func HookStatus(root string) (*HookReport, error) {
	dir, err := HooksDir(root)
	if err != nil {
		return nil, err
	}
	rep := &HookReport{Dir: dir}
	for _, name := range HookNames {
		path := filepath.Join(dir, name)
		st := HookState{Name: name, Path: path, State: "absent"}
		if data, err := os.ReadFile(path); err == nil {
			if strings.Contains(string(data), HookMarker) {
				st.State = "vcf"
			} else {
				st.State = "foreign"
			}
		}
		rep.Hooks = append(rep.Hooks, st)
	}
	return rep, nil
}

// hookScript 生成薄壳。exe 为安装时的绝对路径；找不到时回退 PATH 上的 vcf。
// 用 sh 而非平台专属脚本：Git for Windows 自带 sh，三平台同一份内容。
func hookScript(name, exe string) string {
	return fmt.Sprintf(`#!/bin/sh
# %s v1 — managed by VibeCoding Framework. Do not edit; use 'vcf hooks uninstall'.
VCF_BIN=%s
if [ ! -x "$VCF_BIN" ]; then
  VCF_BIN=vcf
fi
if ! command -v "$VCF_BIN" >/dev/null 2>&1; then
  echo "vcf hook: CLI not found; install it or run 'vcf hooks uninstall'" >&2
  exit 1
fi
exec "$VCF_BIN" hooks run %s --project "$(pwd)" "$@"
`, HookMarker, shQuote(exe), name)
}

// shQuote 单引号包裹并转义内部单引号，避免路径中的空格与特殊字符被 shell 解释。
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// InstallHooks 安装 VCF 钩子。已存在的非 VCF 钩子一律跳过并报告，绝不覆盖。
func InstallHooks(root, exe string) (*HookReport, error) {
	rep, err := HookStatus(root)
	if err != nil {
		return nil, err
	}
	if err := platform.EnsureDir(rep.Dir, 0o755); err != nil {
		return nil, err
	}
	for i := range rep.Hooks {
		h := &rep.Hooks[i]
		if h.State == "foreign" {
			rep.Skipped = append(rep.Skipped, h.Name)
			continue
		}
		if err := platform.AtomicWrite(h.Path, []byte(hookScript(h.Name, exe)), 0o755); err != nil {
			return nil, err
		}
		h.State = "vcf"
	}
	if len(rep.Skipped) > 0 {
		rep.Note = "existing non-VCF hooks were preserved; chain 'vcf hooks run <name>' from them to enable the gate"
	}
	return rep, nil
}

// UninstallHooks 只移除 VCF 拥有的钩子。
func UninstallHooks(root string) (*HookReport, error) {
	rep, err := HookStatus(root)
	if err != nil {
		return nil, err
	}
	for i := range rep.Hooks {
		h := &rep.Hooks[i]
		if h.State != "vcf" {
			if h.State == "foreign" {
				rep.Skipped = append(rep.Skipped, h.Name)
			}
			continue
		}
		if err := os.Remove(h.Path); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		h.State = "absent"
	}
	return rep, nil
}

// HookDecision 是门禁裁决。Code 沿用 CLI 退出码契约。
type HookDecision struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason,omitempty"`
	Code    int    `json:"code"`
}

func allow() HookDecision { return HookDecision{Allowed: true} }

func deny(code int, format string, a ...any) HookDecision {
	return HookDecision{Code: code, Reason: fmt.Sprintf(format, a...)}
}

// RunHook 执行门禁逻辑。由钩子薄壳调用，也可直接调用以便测试。
func RunHook(root, name string, args []string, stdin io.Reader) HookDecision {
	cfg, _, err := config.Load(root)
	if err != nil {
		return deny(2, "config load failed: %v", err)
	}
	switch name {
	case "pre-commit":
		return preCommit(root, cfg)
	case "commit-msg":
		if len(args) == 0 {
			return deny(2, "commit-msg hook requires the message file path")
		}
		return commitMsg(root, cfg, args[0])
	case "pre-push":
		return prePush(root, cfg, stdin)
	default:
		return deny(2, "unknown hook %q", name)
	}
}

func preCommit(root string, cfg config.Config) HookDecision {
	branch, err := CurrentBranch(root)
	if err != nil {
		return deny(4, "cannot determine branch: %v", err)
	}
	if IsProtected(branch, cfg) {
		return deny(6, "direct commit to protected branch %q is not allowed; use a task branch", branch)
	}
	staged, err := stagedFiles(root)
	if err != nil {
		return deny(4, "cannot read staged files: %v", err)
	}
	for _, f := range staged {
		if security.IsSensitivePath(f) {
			return deny(6, "refusing to commit sensitive file %q", f)
		}
	}
	return allow()
}

// commitMsg 只对 VCF 任务分支强制任务 ID，避免干扰项目原有的提交流程。
func commitMsg(root string, cfg config.Config, path string) HookDecision {
	branch, err := CurrentBranch(root)
	if err != nil {
		return deny(4, "cannot determine branch: %v", err)
	}
	prefix := cfg.Git.BranchPrefix + "/"
	if !strings.HasPrefix(branch, prefix) {
		return allow()
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return deny(2, "cannot read commit message: %v", err)
	}
	msg := strings.TrimSpace(string(data))
	if msg == "" {
		return deny(2, "empty commit message")
	}
	first := strings.SplitN(msg, "\n", 2)[0]
	if !strings.Contains(first, "[") || !strings.Contains(first, "]") {
		return deny(2, "commit on task branch %q must carry a task id, e.g. feat(scope): summary [TASK-...]", branch)
	}
	return allow()
}

const zeroSHA = "0000000000000000000000000000000000000000"

// prePush 读取 git 传入的 <local ref> <local sha> <remote ref> <remote sha> 行。
// 拦截受保护分支推送、分支删除与非快进（强推）。
func prePush(root string, cfg config.Config, stdin io.Reader) HookDecision {
	if stdin == nil {
		return allow()
	}
	data, err := io.ReadAll(stdin)
	if err != nil {
		return deny(2, "cannot read pre-push input: %v", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 4 {
			continue
		}
		localSHA, remoteRef, remoteSHA := fields[1], fields[2], fields[3]
		branch := strings.TrimPrefix(remoteRef, "refs/heads/")
		if branch == remoteRef {
			continue // 非分支引用（如 tag）不在本门禁范围
		}
		if localSHA == zeroSHA {
			return deny(6, "refusing to delete remote branch %q", branch)
		}
		if IsProtected(branch, cfg) {
			return deny(6, "pushing protected branch %q is not allowed; open a PR/MR instead", branch)
		}
		if remoteSHA != zeroSHA && !isAncestor(root, remoteSHA, localSHA) {
			return deny(6, "non-fast-forward push to %q would rewrite shared history (force push is forbidden)", branch)
		}
	}
	return allow()
}

func isAncestor(root, ancestor, descendant string) bool {
	_, err := run(root, defaultTimeout, "merge-base", "--is-ancestor", ancestor, descendant)
	return err == nil
}

func stagedFiles(root string) ([]string, error) {
	out, err := runRaw(root, defaultTimeout, "diff", "--cached", "--name-only", "-z")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, f := range strings.Split(out, "\x00") {
		if f != "" {
			files = append(files, f)
		}
	}
	return files, nil
}
