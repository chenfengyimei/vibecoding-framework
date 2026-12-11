// Package validation 提供统一验证引擎（config/task/docs/repo/all）。
package validation

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/chenfengyimei/vibecoding-framework/internal/config"
	"github.com/chenfengyimei/vibecoding-framework/internal/git"
	"github.com/chenfengyimei/vibecoding-framework/internal/task"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

// Check 是单项验证结果。
type Check struct {
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
}

// Report 是验证报告。
type Report struct {
	Target string  `json:"target"`
	OK     bool    `json:"ok"`
	Checks []Check `json:"checks"`
}

func finalize(target string, checks []Check) Report {
	ok := true
	for _, c := range checks {
		if !c.OK {
			ok = false
		}
	}
	return Report{Target: target, OK: ok, Checks: checks}
}

// Config 验证配置合法性与安全底线。
func Config(root string) Report {
	var checks []Check
	cfg, warnings, err := config.Load(root)
	if err != nil {
		checks = append(checks, Check{Name: "config.load", OK: false, Message: err.Error()})
	} else if err := config.Validate(cfg); err != nil {
		checks = append(checks, Check{Name: "config.validate", OK: false, Message: err.Error()})
	} else {
		checks = append(checks, Check{Name: "config.validate", OK: true})
	}
	checks = append(checks, Check{Name: "config.safety_floor", OK: len(warnings) == 0, Message: strings.Join(warnings, ",")})
	return finalize("config", checks)
}

// Task 验证任务状态一致性。
func Task(root string) Report {
	var checks []Check
	tasks, err := task.List(root)
	if err != nil {
		return finalize("task", []Check{{Name: "task.list", OK: false, Message: err.Error()}})
	}
	valid := map[string]bool{}
	for _, s := range task.AllStatuses() {
		valid[s] = true
	}
	for _, t := range tasks {
		ok := valid[t.Status] && t.Rev >= 1 && t.SchemaVersion >= 1
		msg := ""
		if !ok {
			msg = fmt.Sprintf("status=%s rev=%d schema=%d", t.Status, t.Rev, t.SchemaVersion)
		}
		checks = append(checks, Check{Name: "task." + t.ID, OK: ok, Message: msg})
	}
	if len(tasks) == 0 {
		checks = append(checks, Check{Name: "task.none", OK: true, Message: "no tasks"})
	}
	return finalize("task", checks)
}

var eightElements = []string{"Purpose", "Responsibilities", "Structure", "Entry Points", "Dependencies", "Ownership", "Rules", "Related"}

// Docs 验证目录导航 README 八要素。
func Docs(root string) Report {
	var checks []Check
	vcf := workspace.Root(root)
	dirs := []string{"", "core", "adapters", "templates", "schemas", "toolchains", "config", "project", "state", "runtime", "bin", "state/audits"}
	for _, d := range dirs {
		// bin/ 是可选本地 CLI 目录，模式 B 规则包不含它。
		// state/audits/ 只在项目用过终局审计后存在（旧版升级来的项目可能没有）。
		if d == "bin" || d == "state/audits" {
			if _, err := os.Stat(filepath.Join(vcf, d)); err != nil {
				continue
			}
		}
		p := filepath.Join(vcf, d, "README.md")
		name := "docs." + path.Join(d, "README.md")
		data, err := os.ReadFile(p)
		if err != nil {
			checks = append(checks, Check{Name: name, OK: false, Message: "missing"})
			continue
		}
		missing := []string{}
		for _, e := range eightElements {
			if !strings.Contains(string(data), e) {
				missing = append(missing, e)
			}
		}
		checks = append(checks, Check{Name: name, OK: len(missing) == 0, Message: strings.Join(missing, ",")})
	}
	return finalize("docs", checks)
}

// Repo 验证 Git 安全状态。
func Repo(root string) Report {
	var checks []Check
	if _, err := git.Version(); err != nil {
		checks = append(checks, Check{Name: "repo.git_installed", OK: false, Message: "git not found"})
	} else {
		checks = append(checks, Check{Name: "repo.git_installed", OK: true})
	}
	cfg, _, err := config.Load(root)
	if err == nil {
		checks = append(checks, Check{Name: "repo.no_force_push", OK: !cfg.Git.AllowForcePush})
		checks = append(checks, Check{Name: "repo.no_reset_hard", OK: !cfg.Git.AllowResetHard})
		checks = append(checks, Check{Name: "repo.protected_configured", OK: len(cfg.Git.ProtectedBranches) > 0})
	}
	checks = append(checks, Check{Name: "repo.is_repo", OK: git.IsRepo(root)})
	return finalize("repo", checks)
}

// Run 按目标执行验证。
func Run(root, target string) Report {
	switch target {
	case "config":
		return Config(root)
	case "task":
		return Task(root)
	case "docs":
		return Docs(root)
	case "repo":
		return Repo(root)
	case "all":
		var checks []Check
		for _, r := range []Report{Config(root), Task(root), Docs(root), Repo(root)} {
			checks = append(checks, r.Checks...)
		}
		return finalize("all", checks)
	default:
		return Report{Target: target, OK: false, Checks: []Check{{Name: "target", OK: false, Message: "unknown target"}}}
	}
}
