// Package efficiency 实现 S08：工程事件计数、效率报告与跨进程资源并发闸门。
package efficiency

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

// 事件类型。工具调用指一次 CLI 调用；其余为具体工程动作。
const (
	KindTool       = "tool"
	KindTest       = "test"
	KindTestReused = "test_reused"
	KindBuild      = "build"
	KindCommit     = "commit"
	KindPush       = "push"
	KindScan       = "scan"
	KindBlock      = "block"
	KindUnblock    = "unblock"
	KindClaim      = "claim"
)

// Event 是一次可审计的工程动作，追加写入 runtime/logs/events.jsonl。
type Event struct {
	At         string `json:"at"`
	Kind       string `json:"kind"`
	TaskID     string `json:"task_id,omitempty"`
	Holder     string `json:"holder,omitempty"`
	Command    string `json:"command,omitempty"`
	DurationMS int64  `json:"duration_ms,omitempty"`
	Detail     string `json:"detail,omitempty"`
}

func logPath(root string) string {
	return filepath.Join(workspace.Root(root), "runtime", "logs", "events.jsonl")
}

// Record 追加一条事件。未初始化的项目不写入，避免在任意目录创建 .vibecoding。
// 计数是辅助证据，写入失败不得让正在执行的工程操作失败。
func Record(root string, ev Event) {
	if _, err := os.Stat(workspace.Root(root)); err != nil {
		return
	}
	if ev.At == "" {
		ev.At = time.Now().UTC().Format(time.RFC3339)
	}
	data, err := json.Marshal(ev)
	if err != nil {
		return
	}
	path := logPath(root)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(data, '\n'))
}

// Events 读取事件日志；taskID 非空时只返回该任务的事件。
func Events(root, taskID string) ([]Event, error) {
	f, err := os.Open(logPath(root))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Event
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var ev Event
		if json.Unmarshal(line, &ev) != nil {
			continue
		}
		if taskID != "" && ev.TaskID != taskID {
			continue
		}
		out = append(out, ev)
	}
	return out, sc.Err()
}

// Report 是 SPEC 第十一章要求的效率报告，全部字段由真实事件推导。
type Report struct {
	TaskID          string   `json:"task_id,omitempty"`
	From            string   `json:"from,omitempty"`
	To              string   `json:"to,omitempty"`
	Agents          []string `json:"agents"`
	AgentCount      int      `json:"agent_count"`
	ToolCalls       int      `json:"tool_calls"`
	Tests           int      `json:"tests"`
	ReusedTests     int      `json:"reused_tests"`
	RepeatedTests   int      `json:"repeated_tests"`
	Builds          int      `json:"builds"`
	RepeatedBuilds  int      `json:"repeated_builds"`
	Commits         int      `json:"commits"`
	Pushes          int      `json:"pushes"`
	Scans           int      `json:"scans"`
	TestDurationMS  int64    `json:"test_duration_ms"`
	BuildDurationMS int64    `json:"build_duration_ms"`
	BlockedMS       int64    `json:"blocked_ms"`
	Bottlenecks     []string `json:"bottlenecks"`
}

// BuildReport 聚合事件。重复 = 同一命令被真实执行多次（复用命中不算重复）。
func BuildReport(taskID string, events []Event) *Report {
	r := &Report{TaskID: taskID, Agents: []string{}, Bottlenecks: []string{}}
	agents := map[string]bool{}
	testRuns := map[string]int{}
	buildRuns := map[string]int{}
	var blockedSince string
	for _, ev := range events {
		if r.From == "" {
			r.From = ev.At
		}
		r.To = ev.At
		if ev.Holder != "" {
			agents[ev.Holder] = true
		}
		switch ev.Kind {
		case KindTool:
			r.ToolCalls++
		case KindTest:
			r.Tests++
			r.TestDurationMS += ev.DurationMS
			testRuns[ev.Command]++
		case KindTestReused:
			r.ReusedTests++
		case KindBuild:
			r.Builds++
			r.BuildDurationMS += ev.DurationMS
			buildRuns[ev.Command]++
		case KindCommit:
			r.Commits++
		case KindPush:
			r.Pushes++
		case KindScan:
			r.Scans++
		case KindBlock:
			if blockedSince == "" {
				blockedSince = ev.At
			}
		case KindUnblock:
			if blockedSince != "" {
				r.BlockedMS += spanMS(blockedSince, ev.At)
				blockedSince = ""
			}
		}
	}
	if blockedSince != "" {
		r.BlockedMS += spanMS(blockedSince, time.Now().UTC().Format(time.RFC3339))
	}
	for _, n := range testRuns {
		if n > 1 {
			r.RepeatedTests += n - 1
		}
	}
	for _, n := range buildRuns {
		if n > 1 {
			r.RepeatedBuilds += n - 1
		}
	}
	for a := range agents {
		r.Agents = append(r.Agents, a)
	}
	sort.Strings(r.Agents)
	r.AgentCount = len(r.Agents)
	r.Bottlenecks = bottlenecks(r)
	return r
}

func spanMS(from, to string) int64 {
	a, err1 := time.Parse(time.RFC3339, from)
	b, err2 := time.Parse(time.RFC3339, to)
	if err1 != nil || err2 != nil || b.Before(a) {
		return 0
	}
	return b.Sub(a).Milliseconds()
}

func bottlenecks(r *Report) []string {
	out := []string{}
	if r.RepeatedTests > 0 {
		out = append(out, "repeated_tests")
	}
	if r.RepeatedBuilds > 0 {
		out = append(out, "repeated_builds")
	}
	if busy := r.TestDurationMS + r.BuildDurationMS; busy > 0 && r.TestDurationMS*100 >= busy*60 {
		out = append(out, "testing_dominates")
	}
	if r.BlockedMS > 0 {
		out = append(out, "blocked_waiting")
	}
	return out
}

// LoadReport 读取事件并聚合。
func LoadReport(root, taskID string) (*Report, error) {
	events, err := Events(root, taskID)
	if err != nil {
		return nil, err
	}
	return BuildReport(taskID, events), nil
}

// Markdown 渲染效率报告，供 REPORT.md 引用。
func (r *Report) Markdown() string {
	var b strings.Builder
	b.WriteString("## Efficiency Report\n\n| 指标 | 值 |\n| --- | --- |\n")
	rows := []struct {
		name string
		val  any
	}{
		{"Agent 数", r.AgentCount},
		{"工具调用", r.ToolCalls},
		{"测试执行", r.Tests},
		{"测试复用", r.ReusedTests},
		{"重复测试", r.RepeatedTests},
		{"构建执行", r.Builds},
		{"重复构建", r.RepeatedBuilds},
		{"提交", r.Commits},
		{"推送", r.Pushes},
		{"扫描", r.Scans},
		{"测试耗时(ms)", r.TestDurationMS},
		{"构建耗时(ms)", r.BuildDurationMS},
		{"阻塞耗时(ms)", r.BlockedMS},
	}
	for _, row := range rows {
		fmt.Fprintf(&b, "| %s | %v |\n", row.name, row.val)
	}
	b.WriteString("\n瓶颈：")
	if len(r.Bottlenecks) == 0 {
		b.WriteString("未识别")
	} else {
		b.WriteString(strings.Join(r.Bottlenecks, "、"))
	}
	fmt.Fprintf(&b, "\n\n统计窗口：%s → %s（来源 runtime/logs/events.jsonl）\n", r.From, r.To)
	return b.String()
}
