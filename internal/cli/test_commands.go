package cli

import (
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/config"
	"github.com/chenfengyimei/vibecoding-framework/internal/git"
	"github.com/chenfengyimei/vibecoding-framework/internal/intelligence"
	vtesting "github.com/chenfengyimei/vibecoding-framework/internal/testing"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

// changedPaths 返回影响测试的项目变更文件；框架自身目录不参与定级。
func changedPaths(root string) []string {
	files, _ := git.ChangedFiles(root)
	var paths []string
	for _, f := range files {
		if f == workspace.DirName || strings.HasPrefix(f, workspace.DirName+"/") {
			continue
		}
		paths = append(paths, f)
	}
	return paths
}

// failTest 区分资源锁占用（8）与重复重试纪律违规（9），其余按通用分类。
func failTest(stdout, stderr io.Writer, opts options, err error) int {
	code := classify(err)
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "lock busy"):
		code = 8
	case strings.Contains(msg, "max_retries_same_command"):
		code = 9
	}
	return emit(stdout, stderr, opts, Result{Command: "test", ErrorCode: code, Message: err.Error()}, code)
}

func cmdTest(opts options, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return emit(stdout, stderr, opts, Result{Command: "test", ErrorCode: ExitUsage, Message: "usage: vcf test plan|run|evidence|invalidate"}, ExitUsage)
	}
	root := projectRoot(opts)
	sub := args[0]
	f := flag.NewFlagSet("test", flag.ContinueOnError)
	id := f.String("task", "", "任务 ID")
	level := f.String("level", "", "强制等级")
	scope := f.String("scope", "", "范围")
	command := f.String("command", "", "测试命令")
	pub := f.Bool("public-interface", false, "公共接口变化")
	db := f.Bool("database", false, "数据库变化")
	conc := f.Bool("concurrency", false, "并发变化")
	arch := f.Bool("architecture", false, "架构变化")
	final := f.Bool("final", false, "最终验收")
	docs := f.Bool("docs-only", false, "仅文档")
	if err := f.Parse(args[1:]); err != nil {
		return emit(stdout, stderr, opts, Result{Command: "test", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
	}

	switch sub {
	case "plan":
		if resourcesFS == nil {
			return emit(stdout, stderr, opts, Result{Command: "test", ErrorCode: ExitInternal, Message: "resources not loaded"}, ExitInternal)
		}
		idx, _, err := intelligence.Scan(root, resourcesFS, intelligence.Options{})
		if err != nil {
			return fail(stdout, stderr, opts, "test", err)
		}
		tcs, _ := intelligence.LoadToolchains(resourcesFS)
		flags := vtesting.Flags{PublicInterface: *pub, Database: *db, Concurrency: *conc, Architecture: *arch, FinalAcceptance: *final, DocsOnly: *docs}
		lvl := vtesting.DecideLevel(changedPaths(root), flags)
		if *level != "" {
			lvl = *level
		}
		cmds := vtesting.PlanCommands(lvl, idx.Stack, tcs)
		plan := vtesting.Plan{Level: lvl, Commands: cmds, Scope: changedPaths(root), Reason: "decided by impact"}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "test", TaskID: *id, Details: toMap(plan)}, ExitOK)
	case "run":
		if *command == "" {
			return emit(stdout, stderr, opts, Result{Command: "test", ErrorCode: ExitUsage, Message: "--command required"}, ExitUsage)
		}
		cfg, _, err := config.Load(root)
		if err != nil {
			return fail(stdout, stderr, opts, "test", err)
		}
		// SPEC §9：测试单位是完整逻辑任务。批量模式下拒绝无任务归属的临时测试。
		if cfg.Testing.RunAfterChangeBatch && *id == "" {
			return emit(stdout, stderr, opts, Result{
				Command: "test", ErrorCode: ExitUsage, Message: "--task required when testing.run_after_change_batch is true",
				NextAction: "Attribute the run to a task, or set testing.run_after_change_batch=false.",
			}, ExitUsage)
		}
		lvl := *level
		if lvl == "" {
			lvl = vtesting.L1
		}
		ev, err := vtesting.Run(root, *id, *command, *scope, lvl, changedPaths(root), nil, nil, time.Duration(opts.timeout)*time.Second)
		if err != nil {
			return failTest(stdout, stderr, opts, err)
		}
		code := ExitOK
		if ev.ExitCode != 0 {
			code = 9
		}
		return emit(stdout, stderr, opts, Result{OK: ev.ExitCode == 0, Command: "test", TaskID: *id, ErrorCode: code, Details: toMap(ev)}, code)
	case "evidence":
		data, err := os.ReadFile(filepath.Join(workspace.Root(root), "state", "tasks", *id, "VALIDATION.md"))
		if err != nil {
			return fail(stdout, stderr, opts, "test", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "test", TaskID: *id, Details: map[string]any{"validation": string(data)}}, ExitOK)
	case "invalidate":
		if err := vtesting.Invalidate(root); err != nil {
			return fail(stdout, stderr, opts, "test", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "test", Details: map[string]any{"invalidated": true}}, ExitOK)
	default:
		return emit(stdout, stderr, opts, Result{Command: "test", ErrorCode: ExitUsage, Message: "unknown subcommand: " + sub}, ExitUsage)
	}
}
