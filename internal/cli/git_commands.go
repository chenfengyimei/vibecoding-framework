package cli

import (
	"errors"
	"flag"
	"io"
	"strings"

	"github.com/chenfengyimei/vibecoding-framework/internal/config"
	"github.com/chenfengyimei/vibecoding-framework/internal/efficiency"
	"github.com/chenfengyimei/vibecoding-framework/internal/git"
	"github.com/chenfengyimei/vibecoding-framework/internal/gitgov"
)

func gitErrCode(err error) int {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "conflict"):
		return 5
	case strings.Contains(msg, "blocked"), strings.Contains(msg, "forbidden"):
		return 6
	case errors.Is(err, git.ErrGit):
		return 4
	case strings.Contains(msg, "push"), strings.Contains(msg, "merge"), strings.Contains(msg, "remote"), strings.Contains(msg, "branch"):
		return 4
	default:
		return classify(err)
	}
}

func failGit(stdout, stderr io.Writer, opts options, command string, err error) int {
	code := gitErrCode(err)
	return emit(stdout, stderr, opts, Result{Command: command, ErrorCode: code, Message: err.Error()}, code)
}

func cmdGit(opts options, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return emit(stdout, stderr, opts, Result{Command: "git", ErrorCode: ExitUsage, Message: "usage: vcf git status|start|preflight|commit|push|sync|integrate|recover|cleanup|worktree"}, ExitUsage)
	}
	root := projectRoot(opts)
	sub := args[0]
	f := flag.NewFlagSet("git", flag.ContinueOnError)
	id := f.String("task", "", "任务 ID")
	message := f.String("message", "", "提交信息")
	target := f.String("target", "", "目标分支")
	base := f.String("base", "", "基础分支")
	slug := f.String("slug", "", "分支 slug")
	paths := f.String("paths", "", "归属路径（逗号分隔）")
	if err := f.Parse(args[1:]); err != nil {
		return emit(stdout, stderr, opts, Result{Command: "git", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
	}
	var owned []string
	if *paths != "" {
		owned = strings.Split(*paths, ",")
	}
	cfg, _, err := config.Load(root)
	if err != nil {
		return fail(stdout, stderr, opts, "git", err)
	}
	if !cfg.Git.Enabled && sub != "status" {
		return emit(stdout, stderr, opts, Result{
			Command: "git", ErrorCode: 3, Message: "git governance disabled by git.enabled",
			NextAction: "Set git.enabled=true or follow mode B rules manually.",
		}, 3)
	}

	switch sub {
	case "status":
		branch, _ := git.CurrentBranch(root)
		lines, _ := git.StatusLines(root)
		return emit(stdout, stderr, opts, Result{OK: true, Command: "git", Details: map[string]any{"branch": branch, "changes": lines}}, ExitOK)
	case "start":
		t, err := gitgov.Start(root, *id, *base, *slug)
		if err != nil {
			return failGit(stdout, stderr, opts, "git", err)
		}
		details := map[string]any{"branch": t.Branch, "base": t.BaseBranch}
		if cfg.Git.WorktreePolicy == "isolated" {
			path, err := gitgov.Worktree(root, *id, *slug)
			if err != nil {
				return failGit(stdout, stderr, opts, "git", err)
			}
			details["worktree"] = path
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "git", TaskID: t.ID, Details: details}, ExitOK)
	case "preflight":
		rep, err := gitgov.Preflight(root, *id)
		if err != nil {
			return failGit(stdout, stderr, opts, "git", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "git", TaskID: *id, Details: rep}, ExitOK)
	case "commit":
		sha, err := gitgov.Commit(root, *id, *message, owned)
		if err != nil {
			return failGit(stdout, stderr, opts, "git", err)
		}
		efficiency.Record(root, efficiency.Event{Kind: efficiency.KindCommit, TaskID: *id, Detail: sha})
		details := map[string]any{"commit": sha}
		// SPEC §8.4 任务分支默认自动 push；无远程或推送失败不影响已完成的本地提交。
		if cfg.Git.AutoPushTaskBranches && git.RemoteExists(root, "origin") {
			if pushErr := gitgov.Push(root, *id); pushErr != nil {
				details["push_error"] = pushErr.Error()
			} else {
				details["pushed"] = true
				efficiency.Record(root, efficiency.Event{Kind: efficiency.KindPush, TaskID: *id})
			}
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "git", TaskID: *id, Details: details}, ExitOK)
	case "push":
		if err := gitgov.Push(root, *id); err != nil {
			return failGit(stdout, stderr, opts, "git", err)
		}
		efficiency.Record(root, efficiency.Event{Kind: efficiency.KindPush, TaskID: *id})
		return emit(stdout, stderr, opts, Result{OK: true, Command: "git", TaskID: *id, Details: map[string]any{"pushed": true}}, ExitOK)
	case "sync":
		behind, err := gitgov.Sync(root, *id)
		if err != nil {
			return failGit(stdout, stderr, opts, "git", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "git", TaskID: *id, Details: map[string]any{"behind": behind}}, ExitOK)
	case "integrate":
		report, err := gitgov.Integrate(root, *id, *target)
		if err != nil {
			code := 5
			return emit(stdout, stderr, opts, Result{Command: "git", TaskID: *id, ErrorCode: code, Message: err.Error(), Details: toMap(report)}, code)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "git", TaskID: *id, Details: map[string]any{"integrated": true}}, ExitOK)
	case "recover":
		msg, err := gitgov.Recover(root, *id)
		if err != nil {
			return failGit(stdout, stderr, opts, "git", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "git", TaskID: *id, Details: map[string]any{"recover": msg}}, ExitOK)
	case "cleanup":
		msg, err := gitgov.Cleanup(root, *id)
		if err != nil {
			return failGit(stdout, stderr, opts, "git", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "git", TaskID: *id, Details: map[string]any{"cleanup": msg}}, ExitOK)
	case "worktree":
		if cfg.Git.WorktreePolicy == "reuse" {
			return emit(stdout, stderr, opts, Result{
				Command: "git", ErrorCode: 3, Message: "worktree creation disabled by git.worktree_policy=reuse",
			}, 3)
		}
		path, err := gitgov.Worktree(root, *id, *slug)
		if err != nil {
			return failGit(stdout, stderr, opts, "git", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "git", TaskID: *id, Details: map[string]any{"worktree": path}}, ExitOK)
	default:
		return emit(stdout, stderr, opts, Result{Command: "git", ErrorCode: ExitUsage, Message: "unknown subcommand: " + sub}, ExitUsage)
	}
}

func cmdGuard(opts options, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "check" {
		return emit(stdout, stderr, opts, Result{Command: "guard", ErrorCode: ExitUsage, Message: "usage: vcf guard check --op <op>"}, ExitUsage)
	}
	f := flag.NewFlagSet("guard", flag.ContinueOnError)
	op := f.String("op", "", "操作名")
	if err := f.Parse(args[1:]); err != nil {
		return emit(stdout, stderr, opts, Result{Command: "guard", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
	}
	cfg, _, err := config.Load(projectRoot(opts))
	if err != nil {
		return fail(stdout, stderr, opts, "guard", err)
	}
	d := git.Check(*op, cfg)
	code := ExitOK
	if !d.Allowed {
		code = 6
	}
	return emit(stdout, stderr, opts, Result{OK: d.Allowed, Command: "guard", ErrorCode: code, Details: toMap(d)}, code)
}
