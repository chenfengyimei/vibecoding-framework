package quality

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newAudit(t *testing.T) (string, *Audit) {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".vibecoding"), 0o755); err != nil {
		t.Fatal(err)
	}
	a, err := New(root, "终局审计", "全仓")
	if err != nil {
		t.Fatal(err)
	}
	return root, a
}

// 全新审计不得是 PASS：所有验收项未执行、挖掘轮次为零。
func TestFreshAuditIsNotPass(t *testing.T) {
	_, a := newAudit(t)
	v := a.Evaluate()
	if v.Result == VerdictPass {
		t.Fatal("未执行任何验收项却判 PASS")
	}
	if v.ChecksNotRun != len(a.Checks) || v.ChecksNotRun == 0 {
		t.Fatalf("验收项未初始化为未执行: %+v", v)
	}
}

func TestOpenP0BlocksRelease(t *testing.T) {
	_, a := newAudit(t)
	if err := a.AddDefect(Defect{Title: "数据丢失", Severity: P0}); err != nil {
		t.Fatal(err)
	}
	v := a.Evaluate()
	if v.Result != VerdictFail || v.OpenP0P1 != 1 {
		t.Fatalf("未闭环 P0 应判 FAIL: %+v", v)
	}
}

// 声称已修复但无回归证据，不算闭环——这是"不得把未验证描述为已修复"的机器化。
func TestFixedWithoutRegressionIsNotResolved(t *testing.T) {
	_, a := newAudit(t)
	a.AddDefect(Defect{Title: "崩溃", Severity: P1, Status: DefectFixed})
	if v := a.Evaluate(); v.Result != VerdictFail {
		t.Fatalf("无回归证据的 P1 仍被判通过: %+v", v)
	}
	a.Defects[0].Regression = RegressionFail
	if v := a.Evaluate(); v.Result != VerdictFail {
		t.Fatal("回归失败的 P1 仍被判通过")
	}
	a.Defects[0].Regression = RegressionPass
	if v := a.Evaluate(); v.OpenP0P1 != 0 {
		t.Fatalf("回归通过后 P1 应闭环: %+v", v)
	}
}

// P0/P1 不接受"风险已接受"豁免。
func TestP0CannotBeRiskAccepted(t *testing.T) {
	_, a := newAudit(t)
	a.AddDefect(Defect{Title: "权限绕过", Severity: P0, Status: DefectAccepted, RiskNote: "赶发布"})
	v := a.Evaluate()
	if v.Result != VerdictFail {
		t.Fatalf("P0 被风险豁免放行: %+v", v)
	}
}

func TestP2RiskAcceptedIsConditional(t *testing.T) {
	_, a := newAudit(t)
	a.AddDefect(Defect{Title: "边缘样式", Severity: P2, Status: DefectAccepted, RiskNote: "下版修复"})
	markAllChecksPass(a)
	addThreeRounds(a)
	v := a.Evaluate()
	if v.Result != VerdictConditional {
		t.Fatalf("已接受 P2 风险应为 CONDITIONAL PASS: %+v", v)
	}
	if len(v.Limitations) == 0 {
		t.Fatal("CONDITIONAL PASS 必须列出限制条件")
	}
}

func TestOpenP3IsConditionalNotPass(t *testing.T) {
	_, a := newAudit(t)
	a.AddDefect(Defect{Title: "文案", Severity: P3})
	markAllChecksPass(a)
	addThreeRounds(a)
	if v := a.Evaluate(); v.Result != VerdictConditional || v.OpenP2P3 != 1 {
		t.Fatalf("未闭环 P3 应为 CONDITIONAL: %+v", v)
	}
}

func TestFailedCheckBlocks(t *testing.T) {
	_, a := newAudit(t)
	markAllChecksPass(a)
	addThreeRounds(a)
	if err := a.SetCheck("C01", CheckFail, "", ""); err != nil {
		t.Fatal(err)
	}
	if v := a.Evaluate(); v.Result != VerdictFail {
		t.Fatalf("验收项失败应判 FAIL: %+v", v)
	}
}

// 只有全部验收项有证据、无未闭环缺陷、三轮挖掘齐备，才允许 PASS。
func TestPassRequiresEverything(t *testing.T) {
	_, a := newAudit(t)
	markAllChecksPass(a)
	addThreeRounds(a)
	v := a.Evaluate()
	if v.Result != VerdictPass {
		t.Fatalf("应判 PASS: %+v", v)
	}
}

func TestNotRunCheckRequiresReasonAndDowngrades(t *testing.T) {
	_, a := newAudit(t)
	markAllChecksPass(a)
	addThreeRounds(a)
	if err := a.SetCheck("R01", CheckNotRun, "", ""); err == nil {
		t.Fatal("not_run 缺少原因应被拒绝")
	}
	if err := a.SetCheck("R01", CheckNotRun, "", "无并发测试环境"); err != nil {
		t.Fatal(err)
	}
	v := a.Evaluate()
	if v.Result != VerdictConditional {
		t.Fatalf("未执行项应降级为 CONDITIONAL: %+v", v)
	}
	if !strings.Contains(strings.Join(v.Limitations, "|"), "无并发测试环境") {
		t.Fatalf("限制条件未记录原因: %v", v.Limitations)
	}
}

func TestPassCheckRequiresEvidence(t *testing.T) {
	_, a := newAudit(t)
	if err := a.SetCheck("C01", CheckPass, "", ""); err == nil {
		t.Fatal("无证据的 pass 应被拒绝")
	}
	if err := a.SetCheck("C01", CheckPass, "ci run 123", ""); err != nil {
		t.Fatal(err)
	}
}

func TestRoundsMustDifferAndReachThree(t *testing.T) {
	_, a := newAudit(t)
	markAllChecksPass(a)
	if err := a.AddRound("功能与业务逻辑", nil); err != nil {
		t.Fatal(err)
	}
	if err := a.AddRound("功能与业务逻辑", nil); err == nil {
		t.Fatal("重复视角被计为新一轮")
	}
	a.AddRound("代码与系统逻辑", nil)
	if v := a.Evaluate(); v.Result != VerdictConditional || v.RoundsDone != 2 {
		t.Fatalf("两轮不足应降级: %+v", v)
	}
	a.AddRound("攻击者与极端用户", nil)
	if v := a.Evaluate(); v.Result != VerdictPass {
		t.Fatalf("三轮齐备应可 PASS: %+v", v)
	}
}

func TestInvalidSeverityAndStatusRejected(t *testing.T) {
	_, a := newAudit(t)
	if err := a.AddDefect(Defect{Title: "x", Severity: "P9"}); err == nil {
		t.Fatal("非法等级被接受")
	}
	if err := a.AddDefect(Defect{Severity: P1}); err == nil {
		t.Fatal("缺标题被接受")
	}
	if err := a.SetCheck("C01", "maybe", "", ""); err == nil {
		t.Fatal("非法验收状态被接受")
	}
	if err := a.SetCheck("NOPE", CheckPass, "e", ""); err == nil {
		t.Fatal("未知验收项被接受")
	}
	if err := a.UpdateDefect("BUG-999", func(*Defect) {}); err == nil {
		t.Fatal("未知缺陷被接受")
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	root, a := newAudit(t)
	a.AddDefect(Defect{Title: "x", Severity: P2})
	a.Features = append(a.Features, "F001 用户管理")
	if err := Save(root, a); err != nil {
		t.Fatal(err)
	}
	b, err := Load(root, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Defects) != 1 || b.Defects[0].ID != "BUG-001" || len(b.Features) != 1 {
		t.Fatalf("往返丢失数据: %+v", b)
	}
	ids, err := List(root)
	if err != nil || len(ids) != 1 || ids[0] != a.ID {
		t.Fatalf("list=%v err=%v", ids, err)
	}
}

func TestRenderReportsWritesAllDeliverables(t *testing.T) {
	root, a := newAudit(t)
	a.AddDefect(Defect{Title: "空指针", Severity: P1, Module: "core", Location: "a.go:10"})
	files, err := RenderReports(root, a)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"BUGS_AND_RISKS.md", "TEST_CASE_MATRIX.md", "CODE_AUDIT_REPORT.md", "RELEASE_CHECKLIST.md", "QA_PROGRESS.md", "FINAL_ACCEPTANCE_REPORT.md"}
	if len(files) != len(want) {
		t.Fatalf("交付物数量不符: %v", files)
	}
	for _, name := range want {
		data, err := os.ReadFile(filepath.Join(Dir(root), a.ID, name))
		if err != nil {
			t.Fatalf("%s 未生成: %v", name, err)
		}
		if len(data) == 0 {
			t.Fatalf("%s 为空", name)
		}
	}
	final, _ := os.ReadFile(filepath.Join(Dir(root), a.ID, "FINAL_ACCEPTANCE_REPORT.md"))
	if !strings.Contains(string(final), VerdictFail) {
		t.Fatal("最终报告未反映 FAIL 结论")
	}
	bugs, _ := os.ReadFile(filepath.Join(Dir(root), a.ID, "BUGS_AND_RISKS.md"))
	if !strings.Contains(string(bugs), "a.go:10") {
		t.Fatal("缺陷清单缺少位置信息")
	}
}

// 未记录的内容必须显式标注，不能编造。
func TestReportsMarkMissingDataExplicitly(t *testing.T) {
	root, a := newAudit(t)
	if _, err := RenderReports(root, a); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(Dir(root), a.ID, "CODE_AUDIT_REPORT.md"))
	if !strings.Contains(string(data), "未记录") {
		t.Fatal("缺失数据未被显式标注")
	}
}

func markAllChecksPass(a *Audit) {
	for i := range a.Checks {
		a.Checks[i].Status = CheckPass
		a.Checks[i].Evidence = "evidence-" + a.Checks[i].ID
	}
}

func addThreeRounds(a *Audit) {
	a.AddRound("功能与业务逻辑", nil)
	a.AddRound("代码与系统逻辑", nil)
	a.AddRound("攻击者与极端用户", nil)
}
