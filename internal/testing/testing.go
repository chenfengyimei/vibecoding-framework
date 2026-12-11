// Package testing 实现 S05 智能测试治理：L0–L4 决策、影响分析、缓存键复用与证据。
package testing

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/config"
	"github.com/chenfengyimei/vibecoding-framework/internal/efficiency"
	"github.com/chenfengyimei/vibecoding-framework/internal/intelligence"
	"github.com/chenfengyimei/vibecoding-framework/internal/persistence"
	"github.com/chenfengyimei/vibecoding-framework/internal/task"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

// 测试等级。
const (
	L0 = "L0"
	L1 = "L1"
	L2 = "L2"
	L3 = "L3"
	L4 = "L4"
)

// Flags 是影响判定的显式信号。
type Flags struct {
	PublicInterface bool
	Database        bool
	Concurrency     bool
	Architecture    bool
	FinalAcceptance bool
	DocsOnly        bool
}

// Plan 是测试决策结果。
type Plan struct {
	Level    string   `json:"level"`
	Commands []string `json:"commands"`
	Scope    []string `json:"scope"`
	Reason   string   `json:"reason"`
}

// DecideLevel 按 SPEC §9 决策。L0 不运行项目测试；L4 仅最终验收。
func DecideLevel(changed []string, f Flags) string {
	if f.FinalAcceptance {
		return L4
	}
	if f.DocsOnly || allDocs(changed) {
		return L0
	}
	if f.PublicInterface || f.Database || f.Concurrency || f.Architecture {
		return L3
	}
	if len(changed) > 3 {
		return L2
	}
	return L1
}

func allDocs(changed []string) bool {
	if len(changed) == 0 {
		return true
	}
	for _, c := range changed {
		ext := strings.ToLower(filepath.Ext(c))
		if ext != ".md" && ext != ".txt" && ext != ".rst" {
			return false
		}
	}
	return true
}

// PlanCommands 按等级与技术栈选择候选命令（不假设统一命令）。
func PlanCommands(level string, stacks []intelligence.Stack, tcs []intelligence.Toolchain) []string {
	if level == L0 {
		return nil
	}
	var cmds []string
	seen := map[string]bool{}
	add := func(list []string) {
		for _, c := range list {
			if c != "" && !seen[c] {
				seen[c] = true
				cmds = append(cmds, c)
			}
		}
	}
	for _, s := range stacks {
		tc, ok := intelligence.ToolchainByName(tcs, s.Language)
		if !ok {
			continue
		}
		add(tc.Test.Commands.Unit)
		if level == L3 || level == L4 {
			add(tc.Test.Commands.Integration)
		}
		if level == L4 {
			add(tc.Test.Commands.E2E)
		}
	}
	return cmds
}

// CacheInput 是缓存键输入（SPEC §9.5）。
type CacheInput struct {
	Command           string `json:"command"`
	Scope             string `json:"scope"`
	SourceFingerprint string `json:"source_fingerprint"`
	TestFingerprint   string `json:"test_fingerprint"`
	LockHash          string `json:"lock_hash"`
	Runtime           string `json:"runtime"`
	OSArch            string `json:"os_arch"`
	ConfigHash        string `json:"config_hash"`
	DataFingerprint   string `json:"data_fingerprint"`
}

// CacheKey 计算规范化 sha256 缓存键。
func CacheKey(in CacheInput) string {
	data, _ := json.Marshal(in)
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// Evidence 是测试证据。
type Evidence struct {
	EvidenceID   string `json:"evidence_id"`
	TaskID       string `json:"task_id"`
	Level        string `json:"level"`
	Command      string `json:"command"`
	Scope        string `json:"scope"`
	CacheKey     string `json:"cache_key"`
	ExitCode     int    `json:"exit_code"`
	DurationMS   int64  `json:"duration_ms"`
	StdoutDigest string `json:"stdout_digest"`
	ReusedFrom   string `json:"reused_from,omitempty"`
	At           string `json:"at"`
}

func cacheDir(root string) string {
	return filepath.Join(workspace.Root(root), "runtime", "cache", "testing")
}

// LookupCache 按键查找成功证据。
func LookupCache(root, key string) (*Evidence, bool) {
	var ev Evidence
	if err := persistence.ReadJSON(filepath.Join(cacheDir(root), key+".json"), &ev); err != nil {
		return nil, false
	}
	if ev.ExitCode != 0 {
		return nil, false
	}
	return &ev, true
}

// Record 保存证据到 runtime 缓存并追加到任务 VALIDATION.md。
func Record(root, taskID string, ev *Evidence) error {
	if err := persistence.WriteJSON(filepath.Join(cacheDir(root), ev.CacheKey+".json"), ev, 0o644); err != nil {
		return err
	}
	if taskID == "" {
		return nil
	}
	vpath := filepath.Join(workspace.Root(root), "state", "tasks", taskID, "VALIDATION.md")
	line := fmt.Sprintf("\n- [%s] %s | level=%s exit=%d duration=%dms key=%s reused=%s\n",
		ev.At, ev.Command, ev.Level, ev.ExitCode, ev.DurationMS, ev.CacheKey[:12], ev.ReusedFrom)
	f, err := os.OpenFile(vpath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteString(line); err != nil {
		return err
	}
	// 证据必须回写任务，否则 Integrator 无法校验测试证据。
	if _, err := task.Load(root, taskID); err != nil {
		return nil
	}
	_, err = task.Update(root, taskID, func(t *task.Task) {
		for _, ref := range t.TestEvidenceRefs {
			if ref == ev.EvidenceID {
				return
			}
		}
		t.TestEvidenceRefs = append(t.TestEvidenceRefs, ev.EvidenceID)
	})
	return err
}

// Invalidate 清除任务相关缓存（简单清空目录）。
func Invalidate(root string) error {
	return os.RemoveAll(cacheDir(root))
}

// Fingerprint 计算一组文件内容的 sha256。
func Fingerprint(root string, files []string) string {
	sorted := append([]string{}, files...)
	sort.Strings(sorted)
	h := sha256.New()
	for _, f := range sorted {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			continue
		}
		h.Write([]byte(f))
		h.Write(data)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Run 执行项目声明的命令，复用有效缓存，落证据。命令来自项目配置，经 shell 执行。
// 复用开关、重复上限与并发槽位均由配置驱动（SPEC §9.3/§9.4/§11）。
func Run(root, taskID, command, scope, level string, sourceFiles, testFiles, lockFiles []string, timeout time.Duration) (*Evidence, error) {
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	cfg, _, err := config.Load(root)
	if err != nil {
		return nil, err
	}
	in := CacheInput{
		Command:           command,
		Scope:             scope,
		SourceFingerprint: Fingerprint(root, sourceFiles),
		TestFingerprint:   Fingerprint(root, testFiles),
		LockHash:          Fingerprint(root, lockFiles),
		Runtime:           runtime.Version(),
		OSArch:            runtime.GOOS + "/" + runtime.GOARCH,
		ConfigHash:        Fingerprint(root, []string{".vibecoding/config/project.json"}),
	}
	key := CacheKey(in)
	if cfg.Testing.AllowResultReuse {
		if prev, ok := LookupCache(root, key); ok {
			reused := *prev
			reused.ReusedFrom = prev.EvidenceID
			reused.At = time.Now().UTC().Format(time.RFC3339)
			_ = Record(root, taskID, &reused)
			efficiency.Record(root, efficiency.Event{Kind: efficiency.KindTestReused, TaskID: taskID, Command: command})
			return &reused, nil
		}
	}

	if n := attempts(root, key); n > cfg.Testing.MaxRetriesSameCommand {
		return nil, fmt.Errorf("identical command already failed %d times (max_retries_same_command=%d); change the diagnosis instead of retrying",
			n, cfg.Testing.MaxRetriesSameCommand)
	}

	slot, err := efficiency.AcquireSlot(root, efficiency.ResourceTest, cfg.Testing.MaxParallelTests, taskID, timeout+30*time.Second, timeout)
	if err != nil {
		return nil, err
	}
	defer slot.Release()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/C", command)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", command)
	}
	cmd.Dir = root
	start := time.Now()
	out, err := cmd.CombinedOutput()
	dur := time.Since(start).Milliseconds()
	exit := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exit = ee.ExitCode()
		} else {
			exit = -1
		}
	}
	digest := sha256.Sum256(out)
	ev := &Evidence{
		EvidenceID:   key[:16],
		TaskID:       taskID,
		Level:        level,
		Command:      command,
		Scope:        scope,
		CacheKey:     key,
		ExitCode:     exit,
		DurationMS:   dur,
		StdoutDigest: hex.EncodeToString(digest[:]),
		At:           time.Now().UTC().Format(time.RFC3339),
	}
	if exit == 0 {
		clearAttempts(root, key)
	} else {
		bumpAttempts(root, key)
	}
	efficiency.Record(root, efficiency.Event{Kind: efficiency.KindTest, TaskID: taskID, Command: command, DurationMS: dur})
	if recErr := Record(root, taskID, ev); recErr != nil {
		return ev, recErr
	}
	return ev, nil
}

func attemptsPath(root, key string) string {
	return filepath.Join(cacheDir(root), key+".attempts")
}

func attempts(root, key string) int {
	data, err := os.ReadFile(attemptsPath(root, key))
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0
	}
	return n
}

func bumpAttempts(root, key string) {
	_ = os.MkdirAll(cacheDir(root), 0o755)
	_ = os.WriteFile(attemptsPath(root, key), []byte(strconv.Itoa(attempts(root, key)+1)), 0o644)
}

func clearAttempts(root, key string) { _ = os.Remove(attemptsPath(root, key)) }
