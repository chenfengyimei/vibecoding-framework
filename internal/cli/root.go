// Package cli 负责子命令分发、全局参数、统一 JSON 输出与退出码映射。
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/efficiency"
	"github.com/chenfengyimei/vibecoding-framework/internal/git"
	"github.com/chenfengyimei/vibecoding-framework/internal/version"
)

const (
	CLIVersion   = version.CLI
	RulesVersion = version.Rules
)

const (
	ExitOK       = 0
	ExitInternal = 1
	ExitUsage    = 2
)

// Result 是所有命令的统一输出结构，见 docs/cli/CLI.md。
type Result struct {
	OK         bool           `json:"ok"`
	Command    string         `json:"command"`
	TaskID     string         `json:"task_id,omitempty"`
	ErrorCode  int            `json:"error_code"`
	Message    string         `json:"message,omitempty"`
	Details    map[string]any `json:"details,omitempty"`
	NextAction string         `json:"next_action,omitempty"`
}

type options struct {
	jsonOut bool
	project string
	timeout int
	help    bool
}

// Run 解析参数并执行命令，返回进程退出码。
func Run(args []string) int {
	return run(args, os.Stdout, os.Stderr)
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, rest, err := parseGlobal(args)
	if err != nil {
		return emit(stdout, stderr, opts, Result{
			Command:   "parse",
			ErrorCode: ExitUsage,
			Message:   err.Error(),
		}, ExitUsage)
	}

	if opts.help || len(rest) == 0 {
		printHelp(stdout, opts.jsonOut)
		return ExitOK
	}

	git.SetTimeout(time.Duration(opts.timeout) * time.Second)

	cmd := rest[0]
	// 一次 CLI 调用即 Agent 的一次工具调用，构成 SPEC §11 效率报告的分母。
	// hooks run 由 git 自动触发，不是 Agent 的调用，计入会虚高。
	if cmd != "help" && cmd != "version" && cmd != "hooks" {
		efficiency.Record(projectRoot(opts), efficiency.Event{Kind: efficiency.KindTool, Command: strings.Join(rest, " ")})
	}
	switch cmd {
	case "version":
		return emit(stdout, stderr, opts, Result{
			OK:      true,
			Command: "version",
			Details: map[string]any{
				"cli":   CLIVersion,
				"rules": RulesVersion,
				"go":    runtime.Version(),
				"os":    runtime.GOOS,
				"arch":  runtime.GOARCH,
			},
		}, ExitOK)
	case "help":
		printHelp(stdout, opts.jsonOut)
		return ExitOK
	case "init":
		return cmdInit(opts, rest[1:], stdout, stderr)
	case "doctor":
		return cmdDoctor(opts, stdout, stderr)
	case "status":
		return cmdStatus(opts, stdout, stderr)
	case "scan":
		return cmdScan(opts, rest[1:], stdout, stderr)
	case "task":
		return cmdTask(opts, rest[1:], stdout, stderr)
	case "lease":
		return cmdLease(opts, rest[1:], stdout, stderr)
	case "git":
		return cmdGit(opts, rest[1:], stdout, stderr)
	case "guard":
		return cmdGuard(opts, rest[1:], stdout, stderr)
	case "hooks":
		return cmdHooks(opts, rest[1:], stdout, stderr)
	case "test":
		return cmdTest(opts, rest[1:], stdout, stderr)
	case "collab":
		return cmdCollab(opts, rest[1:], stdout, stderr)
	case "efficiency":
		return cmdEfficiency(opts, rest[1:], stdout, stderr)
	case "audit":
		return cmdAudit(opts, rest[1:], stdout, stderr)
	case "config":
		return cmdConfig(opts, rest[1:], stdout, stderr)
	case "validate":
		return cmdValidate(opts, rest[1:], stdout, stderr)
	case "update":
		return cmdUpdate(opts, rest[1:], stdout, stderr)
	case "acceptance":
		return cmdAcceptance(opts, rest[1:], stdout, stderr)
	case "self":
		return cmdSelf(opts, rest[1:], stdout, stderr)
	default:
		return emit(stdout, stderr, opts, Result{
			Command:    cmd,
			ErrorCode:  ExitUsage,
			Message:    fmt.Sprintf("unknown command: %s", cmd),
			NextAction: "Run 'vcf help' to list available commands.",
		}, ExitUsage)
	}
}

func parseGlobal(args []string) (options, []string, error) {
	opts := options{timeout: 60}
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "--json":
			opts.jsonOut = true
		case "--help", "-h":
			opts.help = true
		case "--project", "--timeout":
			if i+1 >= len(args) {
				return opts, nil, fmt.Errorf("flag %s requires a value", a)
			}
			i++
			if a == "--project" {
				opts.project = args[i]
			} else {
				n, err := strconv.Atoi(args[i])
				if err != nil || n <= 0 {
					return opts, nil, fmt.Errorf("invalid --timeout value: %s", args[i])
				}
				opts.timeout = n
			}
		default:
			// 非全局参数（含子命令专属 flag）透传给子命令解析器。
			rest = append(rest, a)
		}
	}
	return opts, rest, nil
}

func emit(stdout, stderr io.Writer, opts options, r Result, code int) int {
	r.OK = code == ExitOK && r.ErrorCode == 0
	if opts.jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(r); err != nil {
			fmt.Fprintln(stderr, err)
			return ExitInternal
		}
		return code
	}
	if r.OK {
		if r.Command == "version" {
			fmt.Fprintf(stdout, "vcf %s (rules %s, %s, %s/%s)\n",
				r.Details["cli"], r.Details["rules"], r.Details["go"], r.Details["os"], r.Details["arch"])
		} else {
			fmt.Fprintln(stdout, r.Message)
		}
	} else {
		fmt.Fprintf(stderr, "error[%d]: %s\n", r.ErrorCode, r.Message)
		if r.NextAction != "" {
			fmt.Fprintf(stderr, "next: %s\n", r.NextAction)
		}
	}
	return code
}

func printHelp(w io.Writer, jsonOut bool) {
	if jsonOut {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		_ = enc.Encode(Result{
			OK:      true,
			Command: "help",
			Details: map[string]any{
				"commands": []string{"version", "help", "init", "doctor", "status", "scan", "task", "lease", "git", "guard", "hooks", "test", "collab", "efficiency", "audit", "config", "validate", "update", "acceptance", "self"},
				"flags":    []string{"--json", "--project", "--timeout"},
			},
		})
		return
	}
	fmt.Fprint(w, `VibeCoding Framework CLI (vcf)

Usage:
  vcf <command> [flags]

Commands:
  version   显示 CLI、规则、Go 运行时与平台版本
  help      显示本帮助
  init      初始化 .vibecoding 与 AGENTS 区块（--mode a|b --git-init）
  doctor    检查框架完整性与运行环境
  status    显示项目接入状态摘要
  scan      扫描项目并生成地图（--full 全量，默认增量）
  task      new|show|list|transition|checkpoint|handoff|resume|board|archive
  lease     acquire|renew|release 任务租约（--id --holder --minutes）
  git       status|start|preflight|commit|push|sync|integrate|recover|cleanup|worktree
  guard     check --op 危险操作权限裁决
  hooks     install|uninstall|status 安装 Git 门禁钩子（不覆盖已有钩子）
  test      plan|run|evidence|invalidate 测试治理（--task --level --command）
  collab    claim|release|check|integrator 多 Agent 协作
  efficiency report|resources 效率报告与并发名额（--task --write）
  audit     new|defect|check|round|feature|status|report|list 终局质量审计
  config    get|set|validate 配置（--key --value）
  validate  config|docs|repo|task|all 统一验证引擎
  update    check|apply|rollback 框架升级与回滚（--source --backup-id）
  acceptance --suite smoke|git|tasks|upgrade|governance|behavior|all [--record] 自动化验收
  self      path|install-local 本地二进制管理

Global flags:
  --json            以统一 JSON 结构输出
  --project <path>  指定项目根目录（默认当前目录）
  --timeout <sec>   Git 与测试命令超时秒数（默认 60；fetch 固定 300）

命令面与退出码见 docs/cli/CLI.md。
`)
}
