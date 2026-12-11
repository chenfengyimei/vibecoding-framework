package cli

import (
	"flag"
	"io"
	"os"

	"github.com/chenfengyimei/vibecoding-framework/internal/git"
)

func cmdHooks(opts options, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return emit(stdout, stderr, opts, Result{Command: "hooks", ErrorCode: ExitUsage, Message: "usage: vcf hooks install|uninstall|status|run"}, ExitUsage)
	}
	root := projectRoot(opts)
	sub := args[0]

	if sub == "run" {
		if len(args) < 2 {
			return emit(stdout, stderr, opts, Result{Command: "hooks", ErrorCode: ExitUsage, Message: "usage: vcf hooks run <name> [args]"}, ExitUsage)
		}
		name := args[1]
		f := flag.NewFlagSet("hooks run", flag.ContinueOnError)
		f.Bool("json", false, "兼容全局参数")
		if err := f.Parse(args[2:]); err != nil {
			return emit(stdout, stderr, opts, Result{Command: "hooks", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
		}
		d := git.RunHook(root, name, f.Args(), os.Stdin)
		code := d.Code
		if d.Allowed {
			code = ExitOK
		}
		return emit(stdout, stderr, opts, Result{
			OK: d.Allowed, Command: "hooks", ErrorCode: code, Message: d.Reason,
			Details: map[string]any{"hook": name, "allowed": d.Allowed},
		}, code)
	}

	switch sub {
	case "install":
		exe, err := os.Executable()
		if err != nil {
			return fail(stdout, stderr, opts, "hooks", err)
		}
		rep, err := git.InstallHooks(root, exe)
		if err != nil {
			return failGit(stdout, stderr, opts, "hooks", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "hooks", Details: toMap(rep)}, ExitOK)
	case "uninstall":
		rep, err := git.UninstallHooks(root)
		if err != nil {
			return failGit(stdout, stderr, opts, "hooks", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "hooks", Details: toMap(rep)}, ExitOK)
	case "status":
		rep, err := git.HookStatus(root)
		if err != nil {
			return failGit(stdout, stderr, opts, "hooks", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "hooks", Details: toMap(rep)}, ExitOK)
	default:
		return emit(stdout, stderr, opts, Result{Command: "hooks", ErrorCode: ExitUsage, Message: "unknown subcommand: " + sub}, ExitUsage)
	}
}
