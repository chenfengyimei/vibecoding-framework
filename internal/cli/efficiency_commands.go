package cli

import (
	"flag"
	"io"
	"os"
	"path/filepath"

	"github.com/chenfengyimei/vibecoding-framework/internal/config"
	"github.com/chenfengyimei/vibecoding-framework/internal/efficiency"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

func cmdEfficiency(opts options, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return emit(stdout, stderr, opts, Result{Command: "efficiency", ErrorCode: ExitUsage, Message: "usage: vcf efficiency report|resources"}, ExitUsage)
	}
	root := projectRoot(opts)
	f := flag.NewFlagSet("efficiency", flag.ContinueOnError)
	id := f.String("task", "", "任务 ID（省略则统计全项目）")
	write := f.Bool("write", false, "把报告写入任务 REPORT.md")
	if err := f.Parse(args[1:]); err != nil {
		return emit(stdout, stderr, opts, Result{Command: "efficiency", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
	}

	switch args[0] {
	case "report":
		rep, err := efficiency.LoadReport(root, *id)
		if err != nil {
			return fail(stdout, stderr, opts, "efficiency", err)
		}
		details := toMap(rep)
		if *write {
			if *id == "" {
				return emit(stdout, stderr, opts, Result{Command: "efficiency", ErrorCode: ExitUsage, Message: "--write requires --task"}, ExitUsage)
			}
			path := filepath.Join(workspace.Root(root), "state", "tasks", *id, "REPORT.md")
			if err := appendSection(path, rep.Markdown()); err != nil {
				return fail(stdout, stderr, opts, "efficiency", err)
			}
			details["written"] = path
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "efficiency", TaskID: *id, Details: details}, ExitOK)
	case "resources":
		cfg, _, err := config.Load(root)
		if err != nil {
			return fail(stdout, stderr, opts, "efficiency", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "efficiency", Details: map[string]any{
			"agents_max_parallel":   cfg.Agents.MaxParallel,
			"agents_active":         efficiency.ActiveHolders(root, efficiency.ResourceAgent),
			"tests_max_parallel":    cfg.Testing.MaxParallelTests,
			"tests_busy":            efficiency.BusySlots(root, efficiency.ResourceTest, cfg.Testing.MaxParallelTests),
			"builds_max_parallel":   cfg.Efficiency.MaxParallelBuilds,
			"builds_busy":           efficiency.BusySlots(root, efficiency.ResourceBuild, cfg.Efficiency.MaxParallelBuilds),
			"result_reuse_enabled":  cfg.Testing.AllowResultReuse,
			"incremental_scan":      cfg.Efficiency.IncrementalProjectScan,
			"max_retries_same_test": cfg.Testing.MaxRetriesSameCommand,
		}}, ExitOK)
	default:
		return emit(stdout, stderr, opts, Result{Command: "efficiency", ErrorCode: ExitUsage, Message: "unknown subcommand: " + args[0]}, ExitUsage)
	}
}

// appendSection 追加一节到报告末尾，不覆盖已有内容。
func appendSection(path, section string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString("\n" + section)
	return err
}
