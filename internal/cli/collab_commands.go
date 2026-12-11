package cli

import (
	"flag"
	"io"
	"strings"

	"github.com/chenfengyimei/vibecoding-framework/internal/collaboration"
	"github.com/chenfengyimei/vibecoding-framework/internal/config"
	"github.com/chenfengyimei/vibecoding-framework/internal/gitgov"
)

func cmdCollab(opts options, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return emit(stdout, stderr, opts, Result{Command: "collab", ErrorCode: ExitUsage, Message: "usage: vcf collab claim|release|check|integrator"}, ExitUsage)
	}
	root := projectRoot(opts)
	sub := args[0]
	f := flag.NewFlagSet("collab", flag.ContinueOnError)
	id := f.String("task", "", "任务 ID")
	holder := f.String("holder", "agent", "持有者")
	minutes := f.Int("minutes", 0, "租约分钟（默认取 tasks.lease_minutes）")
	tasks := f.String("tasks", "", "逗号分隔任务 ID")
	target := f.String("target", "", "目标分支")
	if err := f.Parse(args[1:]); err != nil {
		return emit(stdout, stderr, opts, Result{Command: "collab", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
	}
	if *minutes == 0 {
		cfg, _, err := config.Load(root)
		if err != nil {
			return fail(stdout, stderr, opts, "collab", err)
		}
		*minutes = cfg.Tasks.LeaseMinutes
	}
	switch sub {
	case "claim":
		t, err := collaboration.Claim(root, *id, *holder, *minutes)
		if err != nil {
			return failTask(stdout, stderr, opts, "collab", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "collab", TaskID: t.ID, Details: toMap(t.Lease)}, ExitOK)
	case "release":
		t, err := collaboration.Release(root, *id, *holder)
		if err != nil {
			return failTask(stdout, stderr, opts, "collab", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "collab", TaskID: t.ID, Details: map[string]any{"released": true}}, ExitOK)
	case "check":
		ids := strings.Split(*tasks, ",")
		if len(ids) < 2 {
			return emit(stdout, stderr, opts, Result{Command: "collab", ErrorCode: ExitUsage, Message: "--tasks needs two IDs"}, ExitUsage)
		}
		d, err := collaboration.CheckDisjoint(root, ids[0], ids[1])
		if err != nil {
			return failTask(stdout, stderr, opts, "collab", err)
		}
		conflicts, _ := collaboration.SameFileConflicts(root, ids)
		return emit(stdout, stderr, opts, Result{OK: true, Command: "collab", Details: map[string]any{"disjoint": d.Disjoint, "overlap": d.Overlap, "conflicts": conflicts}}, ExitOK)
	case "integrator":
		rep, err := collaboration.IntegratorCheck(root, *id, *target)
		if err != nil {
			return failTask(stdout, stderr, opts, "collab", err)
		}
		code := ExitOK
		if !rep.Allowed {
			code = 3
		}
		details := toMap(rep)
		// git.auto_integrate=false 时只出裁决，合并仍由显式 vcf git integrate 触发。
		cfg, _, cfgErr := config.Load(root)
		if cfgErr != nil {
			return fail(stdout, stderr, opts, "collab", cfgErr)
		}
		if rep.Allowed && cfg.Git.AutoIntegrate {
			report, ierr := gitgov.Integrate(root, *id, *target)
			if ierr != nil {
				return emit(stdout, stderr, opts, Result{Command: "collab", TaskID: *id, ErrorCode: 5, Message: ierr.Error(), Details: toMap(report)}, 5)
			}
			details["integrated"] = true
		}
		return emit(stdout, stderr, opts, Result{OK: rep.Allowed, Command: "collab", TaskID: *id, ErrorCode: code, Details: details}, code)
	default:
		return emit(stdout, stderr, opts, Result{Command: "collab", ErrorCode: ExitUsage, Message: "unknown subcommand: " + sub}, ExitUsage)
	}
}
