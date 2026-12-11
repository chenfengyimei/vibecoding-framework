package testing

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	tt "testing"

	"github.com/chenfengyimei/vibecoding-framework/internal/persistence"
)

// writeProjectConfig 写入项目级覆盖配置。Load 会把它合并到内置默认之上。
func writeProjectConfig(t *tt.T, root, body string) {
	t.Helper()
	dir := filepath.Join(root, ".vibecoding", "config")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	full := `{"schema_version":` + strconv.Itoa(persistence.CurrentSchemaVersion) + `,` + body + `}`
	if err := os.WriteFile(filepath.Join(dir, "project.json"), []byte(full), 0o644); err != nil {
		t.Fatal(err)
	}
}

// testing.allow_result_reuse=false 必须真的禁用复用，而不是被忽略。
func TestAllowResultReuseFalseForcesRerun(t *tt.T) {
	root := t.TempDir()
	src := filepath.Join(root, "a.txt")
	os.WriteFile(src, []byte("v1"), 0o644)

	if ev := runEcho(t, root, "echo ok", []string{"a.txt"}); ev.ReusedFrom != "" {
		t.Fatal("首次执行不应复用")
	}
	if ev := runEcho(t, root, "echo ok", []string{"a.txt"}); ev.ReusedFrom == "" {
		t.Fatal("默认配置下应复用")
	}

	writeProjectConfig(t, root, `"testing":{"allow_result_reuse":false}`)
	ev := runEcho(t, root, "echo ok", []string{"a.txt"})
	if ev.ReusedFrom != "" {
		t.Fatalf("allow_result_reuse=false 仍复用了结果: %+v", ev)
	}
}

// SPEC §9.4：相同代码/环境/命令不得无意义重复。超过上限必须拒绝并提示换排查方法。
func TestMaxRetriesSameCommandBlocksBlindRetry(t *tt.T) {
	root := t.TempDir()
	writeProjectConfig(t, root, `"testing":{"max_retries_same_command":1}`)

	for i := 0; i < 2; i++ {
		ev, err := Run(root, "", "exit 1", "s", L1, nil, nil, nil, 0)
		if err != nil {
			t.Fatalf("第 %d 次失败执行应被允许: %v", i+1, err)
		}
		if ev.ExitCode == 0 {
			t.Fatal("命令应失败")
		}
	}
	_, err := Run(root, "", "exit 1", "s", L1, nil, nil, nil, 0)
	if err == nil {
		t.Fatal("超出 max_retries_same_command 仍放行")
	}
	if !strings.Contains(err.Error(), "max_retries_same_command") {
		t.Fatalf("错误未指明重试上限（退出码 9 依赖它）: %v", err)
	}
}

// 代码变化后缓存键改变，重试计数自然重置——修复后的验证不能被旧计数挡住。
func TestRetryCounterResetsWhenSourceChanges(t *tt.T) {
	root := t.TempDir()
	writeProjectConfig(t, root, `"testing":{"max_retries_same_command":0}`)
	src := filepath.Join(root, "a.txt")
	os.WriteFile(src, []byte("v1"), 0o644)

	if _, err := Run(root, "", "exit 1", "s", L1, []string{"a.txt"}, nil, nil, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(root, "", "exit 1", "s", L1, []string{"a.txt"}, nil, nil, 0); err == nil {
		t.Fatal("max=0 时第二次相同失败应被拒绝")
	}
	os.WriteFile(src, []byte("v2"), 0o644)
	if _, err := Run(root, "", "exit 1", "s", L1, []string{"a.txt"}, nil, nil, 0); err != nil {
		t.Fatalf("源码已变化，应允许重新验证: %v", err)
	}
}

// 成功执行不得留下重试计数，否则同一键的后续回归会被历史失败挡住。
func TestSuccessLeavesNoRetryCounter(t *tt.T) {
	root := t.TempDir()
	ev := runEcho(t, root, "echo ok", nil)
	if _, err := os.Stat(attemptsPath(root, ev.CacheKey)); !os.IsNotExist(err) {
		t.Fatalf("成功执行留下了重试计数文件: %v", err)
	}
	failEv, err := Run(root, "", "exit 1", "s", L1, nil, nil, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if attempts(root, failEv.CacheKey) != 1 {
		t.Fatalf("失败执行未计数: %d", attempts(root, failEv.CacheKey))
	}
}
