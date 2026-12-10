package cli

import (
	"errors"
	"flag"
	"io"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/update"
	"github.com/chenfengyimei/vibecoding-framework/internal/validation"
)

func cmdValidate(opts options, args []string, stdout, stderr io.Writer) int {
	target := "all"
	if len(args) > 0 {
		target = args[0]
	}
	switch target {
	case "config", "task", "docs", "repo", "all":
	default:
		return emit(stdout, stderr, opts, Result{Command: "validate", ErrorCode: ExitUsage, Message: "unknown target: " + target}, ExitUsage)
	}
	rep := validation.Run(projectRoot(opts), target)
	code := ExitOK
	if !rep.OK {
		code = 9
	}
	return emit(stdout, stderr, opts, Result{OK: rep.OK, Command: "validate", ErrorCode: code, Details: toMap(rep)}, code)
}

func cmdUpdate(opts options, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return emit(stdout, stderr, opts, Result{Command: "update", ErrorCode: ExitUsage, Message: "usage: vcf update check|apply|rollback"}, ExitUsage)
	}
	root := projectRoot(opts)
	sub := args[0]
	f := flag.NewFlagSet("update", flag.ContinueOnError)
	source := f.String("source", "", "来源目录（含 MANIFEST.json 与框架文件）")
	release := f.String("release", "", "从 GitHub Release 取规则包（tag 或 latest）")
	repo := f.String("repo", update.DefaultRepo, "发布仓库 owner/name")
	backupID := f.String("backup-id", "", "回滚目标备份 ID")
	if err := f.Parse(args[1:]); err != nil {
		return emit(stdout, stderr, opts, Result{Command: "update", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
	}

	// --release 与 --source 二选一；下载校验后作为本地来源使用。
	src := *source
	if *release != "" {
		if *source != "" {
			return emit(stdout, stderr, opts, Result{Command: "update", ErrorCode: ExitUsage, Message: "--source and --release are mutually exclusive"}, ExitUsage)
		}
		dir, cleanup, err := update.FetchRelease(*repo, *release, time.Duration(opts.timeout)*time.Second)
		if err != nil {
			if cleanup != nil {
				cleanup()
			}
			if errors.Is(err, update.ErrInvalidArgument) {
				return emit(stdout, stderr, opts, Result{Command: "update", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
			}
			return fail(stdout, stderr, opts, "update", err)
		}
		defer cleanup()
		src = dir
	}

	switch sub {
	case "check":
		if src == "" {
			return emit(stdout, stderr, opts, Result{Command: "update", ErrorCode: ExitUsage, Message: "--source or --release required"}, ExitUsage)
		}
		rep, err := update.Check(root, src)
		if err != nil {
			return fail(stdout, stderr, opts, "update", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "update", Details: toMap(rep)}, ExitOK)
	case "apply":
		if src == "" {
			return emit(stdout, stderr, opts, Result{Command: "update", ErrorCode: ExitUsage, Message: "--source or --release required"}, ExitUsage)
		}
		rep, err := update.Apply(root, src)
		if err != nil {
			code := classify(err)
			r := Result{Command: "update", ErrorCode: code, Message: err.Error()}
			if rep != nil && rep.BackupID != "" {
				r.Details = map[string]any{"backup_id": rep.BackupID}
				r.NextAction = "Run 'vcf update rollback --backup-id " + rep.BackupID + "' to restore framework files."
			}
			return emit(stdout, stderr, opts, r, code)
		}
		details := toMap(rep)
		details["validate"] = toMap(validation.Run(root, "all"))
		if len(rep.Conflicts) > 0 {
			return emit(stdout, stderr, opts, Result{
				Command: "update", ErrorCode: 5, Details: details,
				Message:    "升级完成但存在双方修改冲突，原文件已保留，新版见 .new",
				NextAction: "Review runtime/backups/<backup-id>-conflicts.md and merge .new files manually.",
			}, 5)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "update", Details: details}, ExitOK)
	case "rollback":
		if *backupID == "" {
			return emit(stdout, stderr, opts, Result{
				Command: "update", ErrorCode: ExitUsage, Message: "--backup-id required",
				Details:    map[string]any{"available": update.ListBackups(root)},
				NextAction: "Pick a backup id from details.available.",
			}, ExitUsage)
		}
		if err := update.Rollback(root, *backupID); err != nil {
			return fail(stdout, stderr, opts, "update", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "update", Details: map[string]any{
			"restored": *backupID, "validate": toMap(validation.Run(root, "all")),
		}}, ExitOK)
	default:
		return emit(stdout, stderr, opts, Result{Command: "update", ErrorCode: ExitUsage, Message: "unknown subcommand: " + sub}, ExitUsage)
	}
}
