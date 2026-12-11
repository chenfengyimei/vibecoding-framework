package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/chenfengyimei/vibecoding-framework/internal/quality"
)

func cmdAudit(opts options, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return emit(stdout, stderr, opts, Result{Command: "audit", ErrorCode: ExitUsage,
			Message: "usage: vcf audit new|defect|check|round|feature|status|report|list"}, ExitUsage)
	}
	root := projectRoot(opts)
	sub := args[0]
	f := flag.NewFlagSet("audit", flag.ContinueOnError)
	id := f.String("id", "", "审计 ID")
	title := f.String("title", "", "标题")
	scope := f.String("scope", "", "范围")
	severity := f.String("severity", "", "P0|P1|P2|P3")
	module := f.String("module", "", "所属模块")
	location := f.String("location", "", "文件与行号")
	desc := f.String("desc", "", "问题描述")
	repro := f.String("repro", "", "复现步骤")
	expected := f.String("expected", "", "预期结果")
	actual := f.String("actual", "", "实际结果")
	cause := f.String("cause", "", "根本原因")
	fix := f.String("fix", "", "修复方案")
	status := f.String("status", "", "状态")
	regression := f.String("regression", "", "回归结论 pass|fail|not_run")
	risk := f.String("risk-note", "", "接受风险的理由")
	bug := f.String("bug", "", "缺陷 ID")
	check := f.String("check", "", "验收项 ID")
	evidence := f.String("evidence", "", "证据位置")
	reason := f.String("reason", "", "未执行/不适用的原因")
	focus := f.String("focus", "", "本轮挖掘视角")
	findings := f.String("findings", "", "本轮发现（逗号分隔）")
	feature := f.String("feature", "", "功能清单条目")
	phase := f.String("phase", "", "阶段")
	if err := f.Parse(args[1:]); err != nil {
		return emit(stdout, stderr, opts, Result{Command: "audit", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
	}

	if sub == "new" {
		a, err := quality.New(root, *title, *scope)
		if err != nil {
			return fail(stdout, stderr, opts, "audit", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "audit", Details: toMap(a)}, ExitOK)
	}
	if sub == "list" {
		ids, err := quality.List(root)
		if err != nil {
			return fail(stdout, stderr, opts, "audit", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "audit", Details: map[string]any{"audits": ids}}, ExitOK)
	}
	if *id == "" {
		return emit(stdout, stderr, opts, Result{Command: "audit", ErrorCode: ExitUsage, Message: "--id required"}, ExitUsage)
	}
	a, err := quality.Load(root, *id)
	if err != nil {
		return fail(stdout, stderr, opts, "audit", err)
	}

	switch sub {
	case "defect":
		if *bug != "" {
			err = a.UpdateDefect(*bug, func(d *quality.Defect) {
				if *status != "" {
					d.Status = *status
				}
				if *regression != "" {
					d.Regression = *regression
				}
				if *risk != "" {
					d.RiskNote = *risk
				}
				if *cause != "" {
					d.RootCause = *cause
				}
				if *fix != "" {
					d.Fix = *fix
				}
				if *severity != "" {
					d.Severity = *severity
				}
			})
		} else {
			err = a.AddDefect(quality.Defect{
				Title: *title, Severity: *severity, Module: *module, Location: *location,
				Description: *desc, Repro: *repro, Expected: *expected, Actual: *actual,
				RootCause: *cause, Fix: *fix, Status: *status, Regression: *regression, RiskNote: *risk,
			})
		}
	case "check":
		err = a.SetCheck(*check, *status, *evidence, *reason)
	case "round":
		var list []string
		if *findings != "" {
			list = strings.Split(*findings, ",")
		}
		err = a.AddRound(*focus, list)
	case "feature":
		if *feature == "" {
			err = fmt.Errorf("--feature required")
		} else {
			a.Features = append(a.Features, *feature)
		}
	case "status":
		v := a.Evaluate()
		code := ExitOK
		if v.Result == quality.VerdictFail {
			code = 9
		}
		return emit(stdout, stderr, opts, Result{OK: v.Result != quality.VerdictFail, Command: "audit", ErrorCode: code, Details: toMap(v)}, code)
	case "report":
		if *phase != "" {
			a.Phase = *phase
		}
		if err := quality.Save(root, a); err != nil {
			return fail(stdout, stderr, opts, "audit", err)
		}
		files, err := quality.RenderReports(root, a)
		if err != nil {
			return fail(stdout, stderr, opts, "audit", err)
		}
		v := a.Evaluate()
		code := ExitOK
		if v.Result == quality.VerdictFail {
			code = 9
		}
		return emit(stdout, stderr, opts, Result{OK: v.Result != quality.VerdictFail, Command: "audit", ErrorCode: code,
			Details: map[string]any{"dir": quality.Dir(root) + "/" + a.ID, "files": files, "verdict": v}}, code)
	default:
		return emit(stdout, stderr, opts, Result{Command: "audit", ErrorCode: ExitUsage, Message: "unknown subcommand: " + sub}, ExitUsage)
	}
	if err != nil {
		return emit(stdout, stderr, opts, Result{Command: "audit", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
	}
	if err := quality.Save(root, a); err != nil {
		return fail(stdout, stderr, opts, "audit", err)
	}
	return emit(stdout, stderr, opts, Result{OK: true, Command: "audit", Details: toMap(a)}, ExitOK)
}
