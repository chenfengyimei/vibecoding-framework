package efficiency

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func tempProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".vibecoding"), 0o755); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestRecordSkipsUninitializedProject(t *testing.T) {
	root := t.TempDir()
	Record(root, Event{Kind: KindTool})
	if _, err := os.Stat(filepath.Join(root, ".vibecoding")); !os.IsNotExist(err) {
		t.Fatalf("未初始化项目被写入了 .vibecoding")
	}
}

func TestRecordAndEventsRoundTrip(t *testing.T) {
	root := tempProject(t)
	Record(root, Event{Kind: KindTest, TaskID: "T1", Command: "go test ./a"})
	Record(root, Event{Kind: KindTest, TaskID: "T2", Command: "go test ./b"})
	all, err := Events(root, "")
	if err != nil || len(all) != 2 {
		t.Fatalf("events=%d err=%v", len(all), err)
	}
	only, err := Events(root, "T1")
	if err != nil || len(only) != 1 || only[0].Command != "go test ./a" {
		t.Fatalf("task filter failed: %+v err=%v", only, err)
	}
	if all[0].At == "" {
		t.Fatal("事件缺少时间戳")
	}
}

// 重复测试只统计真实重复执行；缓存命中是期望行为，不得计为浪费。
func TestReportCountsRepeatedTestsNotReuse(t *testing.T) {
	events := []Event{
		{At: "2026-12-11T10:00:00Z", Kind: KindTool, Holder: "codex"},
		{At: "2026-12-11T10:00:01Z", Kind: KindTest, Command: "npm test", DurationMS: 1000, Holder: "codex"},
		{At: "2026-12-11T10:00:02Z", Kind: KindTest, Command: "npm test", DurationMS: 1000, Holder: "dsh"},
		{At: "2026-12-11T10:00:03Z", Kind: KindTestReused, Command: "npm test"},
		{At: "2026-12-11T10:00:04Z", Kind: KindBuild, Command: "npm run build", DurationMS: 200},
	}
	r := BuildReport("", events)
	if r.Tests != 2 || r.RepeatedTests != 1 {
		t.Fatalf("tests=%d repeated=%d", r.Tests, r.RepeatedTests)
	}
	if r.ReusedTests != 1 {
		t.Fatalf("reused=%d", r.ReusedTests)
	}
	if r.AgentCount != 2 || r.Agents[0] != "codex" || r.Agents[1] != "dsh" {
		t.Fatalf("agents=%v", r.Agents)
	}
	if r.TestDurationMS != 2000 || r.BuildDurationMS != 200 {
		t.Fatalf("durations test=%d build=%d", r.TestDurationMS, r.BuildDurationMS)
	}
	if !hasBottleneck(r, "repeated_tests") || !hasBottleneck(r, "testing_dominates") {
		t.Fatalf("bottlenecks=%v", r.Bottlenecks)
	}
}

func TestReportBlockedSpan(t *testing.T) {
	events := []Event{
		{At: "2026-12-11T10:00:00Z", Kind: KindBlock},
		{At: "2026-12-11T10:02:00Z", Kind: KindUnblock},
		{At: "2026-12-11T11:00:00Z", Kind: KindBlock},
		{At: "2026-12-11T11:00:30Z", Kind: KindUnblock},
	}
	r := BuildReport("T", events)
	if r.BlockedMS != 150000 {
		t.Fatalf("blocked_ms=%d, want 150000", r.BlockedMS)
	}
	if !hasBottleneck(r, "blocked_waiting") {
		t.Fatalf("bottlenecks=%v", r.Bottlenecks)
	}
}

// 未解除的阻塞按当前时间计入，避免长程任务漏报等待成本。
func TestReportOpenBlockCountsUntilNow(t *testing.T) {
	start := time.Now().UTC().Add(-2 * time.Minute).Format(time.RFC3339)
	r := BuildReport("T", []Event{{At: start, Kind: KindBlock}})
	if r.BlockedMS < 110000 {
		t.Fatalf("open block not counted: %d", r.BlockedMS)
	}
}

func TestReportEmptyIsZeroNotPanic(t *testing.T) {
	r := BuildReport("", nil)
	if r.AgentCount != 0 || r.Tests != 0 || len(r.Bottlenecks) != 0 {
		t.Fatalf("empty report not zero: %+v", r)
	}
	if r.Markdown() == "" {
		t.Fatal("markdown empty")
	}
}

func TestMarkdownContainsAllSpecMetrics(t *testing.T) {
	r := BuildReport("T", []Event{{At: "2026-12-11T10:00:00Z", Kind: KindTest, Command: "x", DurationMS: 5}})
	md := r.Markdown()
	for _, key := range []string{"Agent 数", "工具调用", "测试执行", "重复测试", "构建执行", "测试耗时", "阻塞耗时", "瓶颈"} {
		if !strings.Contains(md, key) {
			t.Fatalf("markdown 缺少指标 %s", key)
		}
	}
}

func hasBottleneck(r *Report, want string) bool {
	for _, b := range r.Bottlenecks {
		if b == want {
			return true
		}
	}
	return false
}
