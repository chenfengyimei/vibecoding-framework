package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/chenfengyimei/vibecoding-framework/internal/bootstrap"
	"github.com/chenfengyimei/vibecoding-framework/internal/config"
	"github.com/chenfengyimei/vibecoding-framework/internal/intelligence"
	"github.com/chenfengyimei/vibecoding-framework/internal/platform"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

var resourcesFS fs.FS

// SetResources 注入嵌入资源 FS（由 main 传入 resources.FS）。
func SetResources(f fs.FS) { resourcesFS = f }

func projectRoot(opts options) string {
	if opts.project != "" {
		return opts.project
	}
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return wd
}

func toMap(v any) map[string]any {
	data, err := json.Marshal(v)
	if err != nil {
		return map[string]any{}
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return map[string]any{}
	}
	return m
}

func classify(err error) int {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "git"):
		return 4
	case strings.Contains(msg, "schema"), strings.Contains(msg, "config"), strings.Contains(msg, "parse"):
		return ExitUsage
	default:
		return 3
	}
}

func fail(stdout, stderr io.Writer, opts options, command string, err error) int {
	code := classify(err)
	return emit(stdout, stderr, opts, Result{Command: command, ErrorCode: code, Message: err.Error()}, code)
}

func cmdInit(opts options, args []string, stdout, stderr io.Writer) int {
	f := flag.NewFlagSet("init", flag.ContinueOnError)
	mode := f.String("mode", "a", "运行模式 a|b")
	gitInit := f.Bool("git-init", false, "授权初始化 Git")
	force := f.Bool("force", false, "强制")
	rulesVer := f.String("rules-version", RulesVersion, "规则版本")
	if err := f.Parse(args); err != nil {
		return emit(stdout, stderr, opts, Result{Command: "init", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
	}
	if resourcesFS == nil {
		return emit(stdout, stderr, opts, Result{Command: "init", ErrorCode: ExitInternal, Message: "resources not loaded"}, ExitInternal)
	}
	res, err := bootstrap.Init(resourcesFS, projectRoot(opts), bootstrap.InitOptions{
		Mode: *mode, RulesVersion: *rulesVer, GitInit: *gitInit, Force: *force,
	})
	if err != nil {
		return fail(stdout, stderr, opts, "init", err)
	}
	return emit(stdout, stderr, opts, Result{OK: true, Command: "init", Details: toMap(res)}, ExitOK)
}

func cmdDoctor(opts options, stdout, stderr io.Writer) int {
	d := bootstrap.Doctor(projectRoot(opts))
	code := ExitOK
	if !d.OK {
		code = 9
	}
	return emit(stdout, stderr, opts, Result{OK: d.OK, Command: "doctor", ErrorCode: code, Details: toMap(d)}, code)
}

func cmdStatus(opts options, stdout, stderr io.Writer) int {
	s := bootstrap.Status(projectRoot(opts))
	return emit(stdout, stderr, opts, Result{OK: true, Command: "status", Details: toMap(s)}, ExitOK)
}

func cmdScan(opts options, args []string, stdout, stderr io.Writer) int {
	f := flag.NewFlagSet("scan", flag.ContinueOnError)
	full := f.Bool("full", false, "全量扫描")
	if err := f.Parse(args); err != nil {
		return emit(stdout, stderr, opts, Result{Command: "scan", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
	}
	if resourcesFS == nil {
		return emit(stdout, stderr, opts, Result{Command: "scan", ErrorCode: ExitInternal, Message: "resources not loaded"}, ExitInternal)
	}
	idx, reused, err := intelligence.Scan(projectRoot(opts), resourcesFS, intelligence.Options{Full: *full})
	if err != nil {
		return fail(stdout, stderr, opts, "scan", err)
	}
	langs := make([]string, 0, len(idx.Stack))
	for _, s := range idx.Stack {
		langs = append(langs, s.Language)
	}
	return emit(stdout, stderr, opts, Result{OK: true, Command: "scan", Details: map[string]any{
		"stacks": langs, "modules": len(idx.Modules), "key_files": len(idx.KeyFiles),
		"reused": reused, "unknowns": idx.Unknowns,
	}}, ExitOK)
}

func cmdConfig(opts options, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return emit(stdout, stderr, opts, Result{Command: "config", ErrorCode: ExitUsage, Message: "usage: vcf config get|set|validate"}, ExitUsage)
	}
	root := projectRoot(opts)
	sub := args[0]
	f := flag.NewFlagSet("config", flag.ContinueOnError)
	key := f.String("key", "", "配置键（dot 路径）")
	value := f.String("value", "", "配置值")
	if err := f.Parse(args[1:]); err != nil {
		return emit(stdout, stderr, opts, Result{Command: "config", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
	}
	switch sub {
	case "get":
		if *key == "" {
			return emit(stdout, stderr, opts, Result{Command: "config", ErrorCode: ExitUsage, Message: "--key required"}, ExitUsage)
		}
		cfg, _, err := config.Load(root)
		if err != nil {
			return fail(stdout, stderr, opts, "config", err)
		}
		v, err := config.GetKey(cfg, *key)
		if err != nil {
			return fail(stdout, stderr, opts, "config", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "config", Details: map[string]any{"key": *key, "value": v}}, ExitOK)
	case "set":
		if *key == "" {
			return emit(stdout, stderr, opts, Result{Command: "config", ErrorCode: ExitUsage, Message: "--key and --value required"}, ExitUsage)
		}
		warnings, err := config.SetProjectOverride(root, *key, *value)
		if err != nil {
			return fail(stdout, stderr, opts, "config", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "config", Details: map[string]any{"key": *key, "value": *value, "warnings": warnings}}, ExitOK)
	case "validate":
		cfg, warnings, err := config.Load(root)
		if err != nil {
			return fail(stdout, stderr, opts, "config", err)
		}
		if err := config.Validate(cfg); err != nil {
			return emit(stdout, stderr, opts, Result{Command: "config", ErrorCode: 9, Message: err.Error()}, 9)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "config", Details: map[string]any{"valid": true, "warnings": warnings}}, ExitOK)
	default:
		return emit(stdout, stderr, opts, Result{Command: "config", ErrorCode: ExitUsage, Message: "unknown subcommand: " + sub}, ExitUsage)
	}
}

func cmdValidate(opts options, args []string, stdout, stderr io.Writer) int {
	sub := "all"
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "config":
		return cmdConfig(opts, []string{"validate"}, stdout, stderr)
	case "docs", "repo", "task", "all":
		return emit(stdout, stderr, opts, Result{
			Command: "validate", ErrorCode: 3,
			Message:    fmt.Sprintf("validate %s 将在后续里程碑交付（M1 仅支持 config）", sub),
			NextAction: "Use 'vcf validate config' for now.",
		}, 3)
	default:
		return emit(stdout, stderr, opts, Result{Command: "validate", ErrorCode: ExitUsage, Message: "unknown target: " + sub}, ExitUsage)
	}
}

func cmdSelf(opts options, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return emit(stdout, stderr, opts, Result{Command: "self", ErrorCode: ExitUsage, Message: "usage: vcf self path|install-local"}, ExitUsage)
	}
	exe, err := os.Executable()
	if err != nil {
		return fail(stdout, stderr, opts, "self", err)
	}
	switch args[0] {
	case "path":
		return emit(stdout, stderr, opts, Result{OK: true, Command: "self", Details: map[string]any{"path": exe}}, ExitOK)
	case "install-local":
		root := projectRoot(opts)
		name := "vcf"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		dest := filepath.Join(workspace.Root(root), "bin", name)
		data, err := os.ReadFile(exe)
		if err != nil {
			return fail(stdout, stderr, opts, "self", err)
		}
		if err := platform.AtomicWrite(dest, data, 0o755); err != nil {
			return fail(stdout, stderr, opts, "self", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "self", Details: map[string]any{
			"dest": dest, "note": "bin/ 已被 .vibecoding/.gitignore 排除，不提交",
		}}, ExitOK)
	default:
		return emit(stdout, stderr, opts, Result{Command: "self", ErrorCode: ExitUsage, Message: "unknown subcommand: " + args[0]}, ExitUsage)
	}
}
