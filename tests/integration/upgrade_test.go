package integration

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/chenfengyimei/vibecoding-framework/internal/bootstrap"
	"github.com/chenfengyimei/vibecoding-framework/internal/config"
	"github.com/chenfengyimei/vibecoding-framework/internal/task"
	"github.com/chenfengyimei/vibecoding-framework/internal/update"
	"github.com/chenfengyimei/vibecoding-framework/internal/validation"
	"github.com/chenfengyimei/vibecoding-framework/resources"
)

// upgradeFixture 建立已初始化项目与一个新版来源目录。
func upgradeFixture(t *testing.T) (root, source string) {
	t.Helper()
	root = t.TempDir()
	if _, err := bootstrap.Init(resources.FS, root, bootstrap.InitOptions{GitInit: true}); err != nil {
		t.Fatal(err)
	}
	source = filepath.Join(t.TempDir(), ".vibecoding")
	if _, err := bootstrap.Init(resources.FS, filepath.Dir(source), bootstrap.InitOptions{}); err != nil {
		t.Fatal(err)
	}
	return root, source
}

func read(t *testing.T, p string) string {
	t.Helper()
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func write(t *testing.T, p, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func appendRule(t *testing.T, base, rel, line string) {
	t.Helper()
	p := filepath.Join(base, filepath.FromSlash(rel))
	write(t, p, read(t, p)+line)
}

func has(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// U01：正常升级更新未修改的框架文件，验证仍通过。
func TestU01NormalUpgrade(t *testing.T) {
	root, source := upgradeFixture(t)
	appendRule(t, source, "core/PRINCIPLES.md", "\n<!-- v2 rule -->\n")

	rep, err := update.Check(root, source)
	if err != nil {
		t.Fatal(err)
	}
	if !has(rep.Updated, "core/PRINCIPLES.md") {
		t.Fatalf("U01 expected update, got %+v", rep)
	}
	applied, err := update.Apply(root, source)
	if err != nil {
		t.Fatal(err)
	}
	if len(applied.Conflicts) != 0 || applied.BackupID == "" {
		t.Fatalf("U01 unexpected result: %+v", applied)
	}
	if !strings.Contains(read(t, filepath.Join(root, ".vibecoding", "core", "PRINCIPLES.md")), "v2 rule") {
		t.Fatal("U01 framework file not upgraded")
	}
	if r := validation.Run(root, "all"); !r.OK {
		t.Fatalf("U01 validate after upgrade failed: %+v", r.Checks)
	}
}

// U02：升级不覆盖 config/project.json。
func TestU02ProjectConfigPreserved(t *testing.T) {
	root, source := upgradeFixture(t)
	if _, err := config.SetProjectOverride(root, "git.branch_prefix", "team"); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(root, ".vibecoding", "config", "project.json")
	before := read(t, p)
	appendRule(t, source, "core/PRINCIPLES.md", "\n<!-- v2 -->\n")
	if _, err := update.Apply(root, source); err != nil {
		t.Fatal(err)
	}
	if read(t, p) != before {
		t.Fatal("U02 project.json overwritten by upgrade")
	}
}

// U03：升级不覆盖项目地图手写内容。
func TestU03HandwrittenMapPreserved(t *testing.T) {
	root, source := upgradeFixture(t)
	p := filepath.Join(root, ".vibecoding", "project", "modules", "PAYMENT.md")
	hand := "# PAYMENT\n\n手写知识：结算走异步队列。\n"
	write(t, p, hand)
	appendRule(t, source, "core/PRINCIPLES.md", "\n<!-- v2 -->\n")
	if _, err := update.Apply(root, source); err != nil {
		t.Fatal(err)
	}
	if read(t, p) != hand {
		t.Fatal("U03 handwritten project map overwritten")
	}
}

// U04：升级后未完成任务状态完整。
func TestU04UnfinishedTaskIntact(t *testing.T) {
	root, source := upgradeFixture(t)
	tk, err := task.New(root, "unfinished", task.LevelStandard, "high", "agent", "win")
	if err != nil {
		t.Fatal(err)
	}
	for _, to := range []string{task.StatusAnalyzing, task.StatusPlanned, task.StatusReady, task.StatusInProgress} {
		if err := task.Transition(tk, to, "progress"); err != nil {
			t.Fatal(err)
		}
		if err := task.Save(root, tk, tk.Rev-1); err != nil {
			t.Fatal(err)
		}
	}
	tk.CompletedItems = []string{"step-1"}
	tk.RemainingItems = []string{"step-2"}
	tk.OwnedPaths = []string{"src/"}
	tk.Rev++
	if err := task.Save(root, tk, tk.Rev-1); err != nil {
		t.Fatal(err)
	}
	before := read(t, task.Path(root, tk.ID))

	appendRule(t, source, "core/PRINCIPLES.md", "\n<!-- v2 -->\n")
	if _, err := update.Apply(root, source); err != nil {
		t.Fatal(err)
	}
	if read(t, task.Path(root, tk.ID)) != before {
		t.Fatal("U04 task.json changed by upgrade")
	}
	after, err := task.Load(root, tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Status != task.StatusInProgress || len(after.CompletedItems) != 1 || len(after.RemainingItems) != 1 {
		t.Fatalf("U04 task state lost: %+v", after)
	}
}

// U05：双方修改同一框架文件 → 保留原文件 + .new + 冲突报告。
func TestU05ConflictReport(t *testing.T) {
	root, source := upgradeFixture(t)
	local := filepath.Join(root, ".vibecoding", "core", "PRINCIPLES.md")
	appendRule(t, filepath.Join(root, ".vibecoding"), "core/PRINCIPLES.md", "\n<!-- local edit -->\n")
	mine := read(t, local)
	appendRule(t, source, "core/PRINCIPLES.md", "\n<!-- upstream edit -->\n")

	rep, err := update.Apply(root, source)
	if err != nil {
		t.Fatal(err)
	}
	if !has(rep.Conflicts, "core/PRINCIPLES.md") {
		t.Fatalf("U05 conflict not detected: %+v", rep)
	}
	if read(t, local) != mine {
		t.Fatal("U05 local edit silently overwritten")
	}
	if !strings.Contains(read(t, local+".new"), "upstream edit") {
		t.Fatal("U05 .new staging missing upstream content")
	}
	report := filepath.Join(root, ".vibecoding", "runtime", "backups", rep.BackupID+"-conflicts.md")
	if !strings.Contains(read(t, report), "core/PRINCIPLES.md") {
		t.Fatal("U05 conflict report missing file entry")
	}
}

// U06：升级中途失败可用备份恢复。
func TestU06FailureRecovery(t *testing.T) {
	root, source := upgradeFixture(t)
	local := filepath.Join(root, ".vibecoding", "core", "PRINCIPLES.md")
	before := read(t, local)
	appendRule(t, source, "core/PRINCIPLES.md", "\n<!-- v2 -->\n")
	// 来源清单仍记录该文件，但文件缺失 → 写入阶段失败。
	if err := os.Remove(filepath.Join(source, "toolchains", "python.json")); err != nil {
		t.Fatal(err)
	}
	rep, err := update.Apply(root, source)
	if err == nil {
		t.Fatal("U06 expected failure on missing source file")
	}
	if rep == nil || rep.BackupID == "" {
		t.Fatal("U06 backup id not reported on failure")
	}
	if err := update.Rollback(root, rep.BackupID); err != nil {
		t.Fatal(err)
	}
	if read(t, local) != before {
		t.Fatal("U06 rollback did not restore framework file")
	}
	if r := validation.Run(root, "all"); !r.OK {
		t.Fatalf("U06 validate after recovery failed: %+v", r.Checks)
	}
}

// U07：回滚只恢复 framework-owned，不碰项目数据。
func TestU07RollbackKeepsProjectData(t *testing.T) {
	root, source := upgradeFixture(t)
	local := filepath.Join(root, ".vibecoding", "core", "PRINCIPLES.md")
	before := read(t, local)
	appendRule(t, source, "core/PRINCIPLES.md", "\n<!-- v2 -->\n")
	rep, err := update.Apply(root, source)
	if err != nil {
		t.Fatal(err)
	}
	// 升级后继续写项目数据与配置。
	mapPath := filepath.Join(root, ".vibecoding", "project", "PROJECT_INDEX.md")
	write(t, mapPath, "# 手写地图（升级后新增）\n")
	if _, err := config.SetProjectOverride(root, "git.branch_prefix", "team"); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(root, ".vibecoding", "config", "project.json")
	cfgAfter := read(t, cfgPath)
	srcPath := filepath.Join(root, "src", "main.go")
	write(t, srcPath, "package main\n")

	if err := update.Rollback(root, rep.BackupID); err != nil {
		t.Fatal(err)
	}
	if read(t, local) != before {
		t.Fatal("U07 framework file not rolled back")
	}
	if read(t, mapPath) != "# 手写地图（升级后新增）\n" || read(t, cfgPath) != cfgAfter || read(t, srcPath) != "package main\n" {
		t.Fatal("U07 rollback touched project data")
	}
}

// 备份保留最近三次。
func TestUpgradeBackupRetention(t *testing.T) {
	root, source := upgradeFixture(t)
	for i := 0; i < 5; i++ {
		appendRule(t, source, "core/PRINCIPLES.md", "\n<!-- v"+strconv.Itoa(i+2)+" -->\n")
		if _, err := update.Apply(root, source); err != nil {
			t.Fatal(err)
		}
	}
	if ids := update.ListBackups(root); len(ids) != 3 {
		t.Fatalf("expected 3 backups retained, got %d: %v", len(ids), ids)
	}
}
