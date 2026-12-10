// Package bootstrap 编排初始化、环境检查与状态汇总。
package bootstrap

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/chenfengyimei/vibecoding-framework/internal/config"
	"github.com/chenfengyimei/vibecoding-framework/internal/git"
	"github.com/chenfengyimei/vibecoding-framework/internal/intelligence"
	"github.com/chenfengyimei/vibecoding-framework/internal/platform"
	"github.com/chenfengyimei/vibecoding-framework/internal/version"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

// InitOptions 控制初始化。
type InitOptions struct {
	Mode         string
	RulesVersion string
	GitInit      bool // 仅在明确授权下初始化 Git
	Force        bool
}

// InitResult 汇总初始化结果。
type InitResult struct {
	ProjectRoot  string   `json:"project_root"`
	Mode         string   `json:"mode"`
	RulesVersion string   `json:"rules_version"`
	GitRepo      bool     `json:"git_repo"`
	GitBranch    string   `json:"git_branch,omitempty"`
	GitVersion   string   `json:"git_version,omitempty"`
	FilesWritten int      `json:"files_written"`
	Stacks       []string `json:"stacks,omitempty"`
	Warnings     []string `json:"warnings,omitempty"`
}

// Init 物化框架、合并 AGENTS、加载并校验配置。幂等。
func Init(fsys fs.FS, projectRoot string, opts InitOptions) (InitResult, error) {
	root, err := filepath.Abs(projectRoot)
	if err != nil {
		return InitResult{}, err
	}
	if opts.Mode == "" {
		opts.Mode = "a"
	}
	if opts.RulesVersion == "" {
		opts.RulesVersion = version.Rules
	}
	res := InitResult{ProjectRoot: root, Mode: opts.Mode, RulesVersion: opts.RulesVersion}

	if v, err := git.Version(); err == nil {
		res.GitVersion = v
	}
	res.GitRepo = git.IsRepo(root)
	if !res.GitRepo && opts.GitInit {
		if err := git.Init(root, "main"); err != nil {
			return res, fmt.Errorf("git init: %w", err)
		}
		res.GitRepo = true
	}
	if res.GitRepo {
		if b, err := git.CurrentBranch(root); err == nil {
			res.GitBranch = b
		}
	}

	manifest, err := workspace.Materialize(fsys, root, workspace.Options{
		Mode: opts.Mode, RulesVersion: opts.RulesVersion, Force: opts.Force,
	})
	if err != nil {
		return res, err
	}
	res.FilesWritten = len(manifest.Files)

	cfg, warnings, err := config.Load(root)
	if err != nil {
		return res, err
	}
	res.Warnings = append(res.Warnings, warnings...)
	if err := config.Validate(cfg); err != nil {
		return res, err
	}
	idx, _, err := intelligence.Scan(root, fsys, intelligence.Options{Full: true, RulesVersion: opts.RulesVersion})
	if err != nil {
		return res, err
	}
	for _, s := range idx.Stack {
		res.Stacks = append(res.Stacks, s.Language)
	}
	if !res.GitRepo {
		res.Warnings = append(res.Warnings, "no git repository; run with --git-init only if authorized")
	}
	return res, nil
}

// Check 是单项环境检查结果。
type Check struct {
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
}

// DoctorResult 汇总环境检查。
type DoctorResult struct {
	OK     bool    `json:"ok"`
	Checks []Check `json:"checks"`
}

// Doctor 检查框架完整性与运行环境。
func Doctor(projectRoot string) DoctorResult {
	root := workspace.Root(projectRoot)
	var checks []Check
	add := func(name string, ok bool, msg string) {
		checks = append(checks, Check{Name: name, OK: ok, Message: msg})
	}

	_, err := os.Stat(root)
	add("framework_dir", err == nil, root)

	ver, err := os.ReadFile(filepath.Join(root, "VERSION"))
	add("version", err == nil, strings.TrimSpace(string(ver)))

	_, err = os.Stat(filepath.Join(root, "MANIFEST.json"))
	add("manifest", err == nil, "")

	cfg, warnings, err := config.Load(projectRoot)
	if err != nil {
		add("config", false, err.Error())
	} else if err := config.Validate(cfg); err != nil {
		add("config", false, err.Error())
	} else {
		msg := "valid"
		if len(warnings) > 0 {
			msg = "valid (safety floor clamped: " + strings.Join(warnings, ", ") + ")"
		}
		add("config", true, msg)
	}

	agents, _, _ := platform.ReadFileIfExists(filepath.Join(projectRoot, "AGENTS.md"))
	add("agents_block", strings.Contains(string(agents), "VCF:BEGIN"), "")

	if v, err := git.Version(); err != nil {
		add("git_installed", false, "git not found")
	} else {
		add("git_installed", true, v)
	}
	repo := git.IsRepo(projectRoot)
	add("git_repo", repo, "")
	if repo {
		b, _ := git.CurrentBranch(projectRoot)
		add("git_branch", b != "", b)
	}

	ok := true
	for _, c := range checks {
		if !c.OK {
			ok = false
		}
	}
	return DoctorResult{OK: ok, Checks: checks}
}

// StatusResult 是项目状态摘要。
type StatusResult struct {
	Initialized  bool   `json:"initialized"`
	Mode         string `json:"mode,omitempty"`
	RulesVersion string `json:"rules_version,omitempty"`
	GitRepo      bool   `json:"git_repo"`
	GitBranch    string `json:"git_branch,omitempty"`
}

// Status 返回项目接入状态摘要。
func Status(projectRoot string) StatusResult {
	root := workspace.Root(projectRoot)
	res := StatusResult{GitRepo: git.IsRepo(projectRoot)}
	if _, err := os.Stat(root); err != nil {
		return res
	}
	res.Initialized = true
	if v, err := os.ReadFile(filepath.Join(root, "VERSION")); err == nil {
		res.RulesVersion = strings.TrimSpace(string(v))
	}
	if data, err := os.ReadFile(filepath.Join(root, "config", "project.json")); err == nil {
		if strings.Contains(string(data), `"mode": "b"`) || strings.Contains(string(data), `"mode":"b"`) {
			res.Mode = "b"
		} else {
			res.Mode = "a"
		}
	}
	if res.GitRepo {
		res.GitBranch, _ = git.CurrentBranch(projectRoot)
	}
	return res
}
