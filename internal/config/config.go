// Package config 负责四级配置合并、校验与安全底线裁决。
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/chenfengyimei/vibecoding-framework/internal/persistence"
	"github.com/chenfengyimei/vibecoding-framework/internal/security"
)

// Config 镜像 resources/config/default.json 的结构。
type Config struct {
	SchemaVersion int              `json:"schema_version"`
	Git           GitConfig        `json:"git"`
	Testing       TestingConfig    `json:"testing"`
	Tasks         TasksConfig      `json:"tasks"`
	Agents        AgentsConfig     `json:"agents"`
	Efficiency    EfficiencyConfig `json:"efficiency"`
	Security      SecurityConfig   `json:"security"`
}

type GitConfig struct {
	Enabled              bool     `json:"enabled"`
	BranchPrefix         string   `json:"branch_prefix"`
	WorktreePolicy       string   `json:"worktree_policy"`
	AutoPushTaskBranches bool     `json:"auto_push_task_branches"`
	AutoIntegrate        bool     `json:"auto_integrate"`
	AllowForcePush       bool     `json:"allow_force_push"`
	AllowResetHard       bool     `json:"allow_reset_hard"`
	DeleteMergedBranches bool     `json:"delete_merged_branches"`
	ProtectedBranches    []string `json:"protected_branches"`
}

type TestingConfig struct {
	AllowResultReuse      bool `json:"allow_result_reuse"`
	MaxRetriesSameCommand int  `json:"max_retries_same_command"`
	MaxParallelTests      int  `json:"max_parallel_tests"`
	RunAfterChangeBatch   bool `json:"run_after_change_batch"`
}

type TasksConfig struct {
	DefaultLevel         string `json:"default_level"`
	CheckpointOnPhaseEnd bool   `json:"checkpoint_on_phase_end"`
	LeaseMinutes         int    `json:"lease_minutes"`
}

type AgentsConfig struct {
	MaxParallel          int  `json:"max_parallel"`
	RequireDisjointPaths bool `json:"require_disjoint_paths"`
}

type EfficiencyConfig struct {
	MaxParallelBuilds      int  `json:"max_parallel_builds"`
	IncrementalProjectScan bool `json:"incremental_project_scan"`
}

type SecurityConfig struct {
	AllowDependencyAdditions bool `json:"allow_dependency_additions"`
	AllowProductionCommands  bool `json:"allow_production_commands"`
	AllowExternalPublish     bool `json:"allow_external_publish"`
}

// Default 返回内置默认配置，必须与 resources/config/default.json 一致。
func Default() Config {
	return Config{
		SchemaVersion: persistence.CurrentSchemaVersion,
		Git: GitConfig{
			Enabled: true, BranchPrefix: "vcf", WorktreePolicy: "auto",
			AutoPushTaskBranches: true, AutoIntegrate: false,
			AllowForcePush: false, AllowResetHard: false, DeleteMergedBranches: false,
			ProtectedBranches: []string{"main", "master", "release/*"},
		},
		Testing: TestingConfig{
			AllowResultReuse: true, MaxRetriesSameCommand: 1,
			MaxParallelTests: 1, RunAfterChangeBatch: true,
		},
		Tasks: TasksConfig{
			DefaultLevel: "standard", CheckpointOnPhaseEnd: true, LeaseMinutes: 120,
		},
		Agents:     AgentsConfig{MaxParallel: 2, RequireDisjointPaths: true},
		Efficiency: EfficiencyConfig{MaxParallelBuilds: 1, IncrementalProjectScan: true},
		Security: SecurityConfig{
			AllowDependencyAdditions: false, AllowProductionCommands: false, AllowExternalPublish: false,
		},
	}
}

// Load 按 内置默认 → default.json → project.json → local.json 顺序合并。
// 返回合并后的配置、安全底线收紧警告与错误。CLI 显式参数由调用方另行覆盖。
func Load(projectRoot string) (Config, []string, error) {
	cfg := Default()
	dir := filepath.Join(projectRoot, ".vibecoding", "config")
	for _, name := range []string{"default.json", "project.json", "local.json"} {
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return cfg, nil, fmt.Errorf("read %s: %w", name, err)
		}
		if err := persistence.CheckSchemaVersion(data, persistence.CurrentSchemaVersion); err != nil {
			return cfg, nil, fmt.Errorf("%s: %w", name, err)
		}
		if err := json.Unmarshal(data, &cfg); err != nil {
			return cfg, nil, fmt.Errorf("parse %s: %w", name, err)
		}
	}
	warnings := ClampSafetyFloor(&cfg)
	return cfg, warnings, nil
}

// ClampSafetyFloor 将安全底线键强制为 false，返回被收紧的键列表。
func ClampSafetyFloor(cfg *Config) []string {
	var warnings []string
	if cfg.Git.AllowForcePush {
		cfg.Git.AllowForcePush = false
		warnings = append(warnings, "git.allow_force_push")
	}
	if cfg.Git.AllowResetHard {
		cfg.Git.AllowResetHard = false
		warnings = append(warnings, "git.allow_reset_hard")
	}
	if cfg.Git.DeleteMergedBranches {
		cfg.Git.DeleteMergedBranches = false
		warnings = append(warnings, "git.delete_merged_branches")
	}
	if cfg.Security.AllowProductionCommands {
		cfg.Security.AllowProductionCommands = false
		warnings = append(warnings, "security.allow_production_commands")
	}
	if cfg.Security.AllowExternalPublish {
		cfg.Security.AllowExternalPublish = false
		warnings = append(warnings, "security.allow_external_publish")
	}
	if !cfg.Agents.RequireDisjointPaths {
		cfg.Agents.RequireDisjointPaths = true
		warnings = append(warnings, "agents.require_disjoint_paths")
	}
	return warnings
}

// Validate 校验配置合法性（安全底线已由 ClampSafetyFloor 保证）。
func Validate(cfg Config) error {
	if cfg.SchemaVersion != persistence.CurrentSchemaVersion {
		return fmt.Errorf("unsupported config schema_version %d", cfg.SchemaVersion)
	}
	if strings.TrimSpace(cfg.Git.BranchPrefix) == "" {
		return fmt.Errorf("git.branch_prefix must not be empty")
	}
	if cfg.Testing.MaxRetriesSameCommand < 0 || cfg.Testing.MaxRetriesSameCommand > 1 {
		return fmt.Errorf("testing.max_retries_same_command must be 0 or 1")
	}
	if cfg.Testing.MaxParallelTests < 1 {
		return fmt.Errorf("testing.max_parallel_tests must be >= 1")
	}
	if cfg.Tasks.LeaseMinutes < 1 {
		return fmt.Errorf("tasks.lease_minutes must be >= 1")
	}
	switch cfg.Tasks.DefaultLevel {
	case "quick", "standard", "deep":
	default:
		return fmt.Errorf("tasks.default_level must be quick/standard/deep")
	}
	if cfg.Agents.MaxParallel < 1 || cfg.Agents.MaxParallel > 2 {
		return fmt.Errorf("agents.max_parallel must be 1 or 2")
	}
	if cfg.Efficiency.MaxParallelBuilds < 1 {
		return fmt.Errorf("efficiency.max_parallel_builds must be >= 1")
	}
	for _, k := range security.SafetyFloorKeys {
		v, err := GetKey(cfg, k)
		if err != nil {
			return err
		}
		if b, ok := v.(bool); ok && b {
			return fmt.Errorf("safety floor %s must be false", k)
		}
	}
	for _, k := range security.SafetyFloorTrueKeys {
		v, err := GetKey(cfg, k)
		if err != nil {
			return err
		}
		if b, ok := v.(bool); ok && !b {
			return fmt.Errorf("safety floor %s must be true", k)
		}
	}
	switch cfg.Git.WorktreePolicy {
	case "auto", "reuse", "isolated":
	default:
		return fmt.Errorf("git.worktree_policy must be auto/reuse/isolated")
	}
	return nil
}

func toMap(cfg Config) (map[string]any, error) {
	data, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return m, nil
}

// GetKey 按 dot 路径读取配置值。
func GetKey(cfg Config, key string) (any, error) {
	m, err := toMap(cfg)
	if err != nil {
		return nil, err
	}
	parts := strings.Split(key, ".")
	var cur any = m
	for _, p := range parts {
		mm, ok := cur.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("key %s not found", key)
		}
		cur, ok = mm[p]
		if !ok {
			return nil, fmt.Errorf("key %s not found", key)
		}
	}
	return cur, nil
}

// SetKey 按 dot 路径设置配置值（自动推断 bool/int/float/string），返回新配置。
func SetKey(cfg Config, key, value string) (Config, error) {
	m, err := toMap(cfg)
	if err != nil {
		return cfg, err
	}
	parts := strings.Split(key, ".")
	cur := m
	for i, p := range parts {
		if i == len(parts)-1 {
			cur[p] = parseScalar(value)
			break
		}
		next, ok := cur[p].(map[string]any)
		if !ok {
			return cfg, fmt.Errorf("key %s not found", key)
		}
		cur = next
	}
	data, err := json.Marshal(m)
	if err != nil {
		return cfg, err
	}
	var out Config
	if err := json.Unmarshal(data, &out); err != nil {
		return cfg, err
	}
	ClampSafetyFloor(&out)
	return out, nil
}

func parseScalar(s string) any {
	if s == "true" || s == "false" {
		return s == "true"
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	return s
}
