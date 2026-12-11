package quality

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/chenfengyimei/vibecoding-framework/internal/platform"
)

// RenderReports 生成终局审计交付物。未记录的内容显式标注"未记录"，不编造结论。
func RenderReports(root string, a *Audit) ([]string, error) {
	v := a.Evaluate()
	dir := filepath.Join(Dir(root), a.ID)
	files := map[string]string{
		"BUGS_AND_RISKS.md":          bugsAndRisks(a, v),
		"TEST_CASE_MATRIX.md":        testMatrix(a),
		"CODE_AUDIT_REPORT.md":       codeAudit(a),
		"RELEASE_CHECKLIST.md":       releaseChecklist(a, v),
		"QA_PROGRESS.md":             progress(a, v),
		"FINAL_ACCEPTANCE_REPORT.md": finalReport(a, v),
	}
	var written []string
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := platform.AtomicWrite(path, []byte(body), 0o644); err != nil {
			return written, err
		}
		written = append(written, name)
	}
	return written, nil
}

func orNone(s string) string {
	if strings.TrimSpace(s) == "" {
		return "未记录"
	}
	return s
}

func bugsAndRisks(a *Audit, v Verdict) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 缺陷与风险清单\n\n- 审计: %s\n- 更新时间: %s\n- 结论: %s\n\n", a.ID, a.UpdatedAt, v.Result)
	b.WriteString("已修复与未闭环缺陷一并记录，不只列已修复项。\n\n")
	if len(a.Defects) == 0 {
		b.WriteString("尚未登记缺陷。未发现缺陷不等于没有问题——需完成三轮主动挖掘。\n")
		return b.String()
	}
	b.WriteString("| Bug ID | 等级 | 模块 | 位置 | 状态 | 回归 | 标题 |\n| --- | --- | --- | --- | --- | --- | --- |\n")
	for _, d := range a.Defects {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s |\n",
			d.ID, d.Severity, orNone(d.Module), orNone(d.Location), d.Status, d.Regression, d.Title)
	}
	for _, d := range a.Defects {
		fmt.Fprintf(&b, "\n## %s %s\n\n", d.ID, d.Title)
		fmt.Fprintf(&b, "- 等级/状态/回归: %s / %s / %s\n", d.Severity, d.Status, d.Regression)
		fmt.Fprintf(&b, "- 描述: %s\n- 复现步骤: %s\n- 预期: %s\n- 实际: %s\n- 根本原因: %s\n- 修复方案: %s\n",
			orNone(d.Description), orNone(d.Repro), orNone(d.Expected), orNone(d.Actual), orNone(d.RootCause), orNone(d.Fix))
		if d.RiskNote != "" {
			fmt.Fprintf(&b, "- 接受风险的理由: %s\n", d.RiskNote)
		}
	}
	return b.String()
}

func testMatrix(a *Audit) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 验收项矩阵\n\n- 审计: %s\n- 更新时间: %s\n\n", a.ID, a.UpdatedAt)
	b.WriteString("`not_run` 与 `na` 必须写明原因，不得记为通过。\n\n")
	b.WriteString("| 编号 | 类别 | 验收项 | 状态 | 证据 | 原因 |\n| --- | --- | --- | --- | --- | --- |\n")
	for _, c := range a.Checks {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n",
			c.ID, c.Category, c.Name, c.Status, orNone(c.Evidence), orNone(c.Reason))
	}
	return b.String()
}

func codeAudit(a *Audit) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 代码与架构审计\n\n- 审计: %s\n- 范围: %s\n\n", a.ID, orNone(a.Scope))
	b.WriteString("## 功能清单\n\n")
	if len(a.Features) == 0 {
		b.WriteString("未记录。终局审计要求先建立完整功能清单再判定覆盖率。\n")
	} else {
		for _, f := range a.Features {
			fmt.Fprintf(&b, "- %s\n", f)
		}
	}
	b.WriteString("\n## 按模块的缺陷分布\n\n")
	byModule := map[string][]string{}
	for _, d := range a.Defects {
		m := orNone(d.Module)
		byModule[m] = append(byModule[m], d.ID+"("+d.Severity+","+d.Status+")")
	}
	if len(byModule) == 0 {
		b.WriteString("未记录。\n")
	}
	for m, ids := range byModule {
		fmt.Fprintf(&b, "- %s: %s\n", m, strings.Join(ids, "、"))
	}
	b.WriteString("\n## 主动挖掘轮次\n\n")
	if len(a.Rounds) == 0 {
		b.WriteString("未记录。需三轮不同视角的交叉验证。\n")
	}
	for _, r := range a.Rounds {
		fmt.Fprintf(&b, "### 第 %d 轮 — %s\n\n", r.Index, r.Focus)
		if len(r.Findings) == 0 {
			b.WriteString("本轮未记录发现。\n\n")
			continue
		}
		for _, f := range r.Findings {
			fmt.Fprintf(&b, "- %s\n", f)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func releaseChecklist(a *Audit, v Verdict) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 发布检查清单\n\n- 审计: %s\n- 结论: %s\n\n", a.ID, v.Result)
	for _, c := range a.Checks {
		mark := "[ ]"
		if c.Status == CheckPass || c.Status == CheckNA {
			mark = "[x]"
		}
		fmt.Fprintf(&b, "- %s %s %s", mark, c.ID, c.Name)
		if c.Status != CheckPass && c.Status != CheckNA {
			fmt.Fprintf(&b, "（%s：%s）", c.Status, orNone(c.Reason))
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "\n未闭环 P0/P1：%d\n未闭环 P2/P3：%d\n", v.OpenP0P1, v.OpenP2P3)
	if v.Result == VerdictFail {
		b.WriteString("\n**阻止发布**，阻塞项：\n\n")
		for _, s := range v.Blockers {
			fmt.Fprintf(&b, "- %s\n", s)
		}
	}
	return b.String()
}

func progress(a *Audit, v Verdict) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 审计进度\n\n- 审计: %s\n- 阶段: %s\n- 更新时间: %s\n\n", a.ID, a.Phase, a.UpdatedAt)
	fmt.Fprintf(&b, "- 验收项：通过 %d / 失败 %d / 未执行 %d（共 %d）\n", v.ChecksPass, v.ChecksFail, v.ChecksNotRun, len(a.Checks))
	fmt.Fprintf(&b, "- 缺陷：未闭环 P0/P1 %d，未闭环 P2/P3 %d，已登记 %d\n", v.OpenP0P1, v.OpenP2P3, len(a.Defects))
	fmt.Fprintf(&b, "- 主动挖掘：%d/%d 轮\n\n", v.RoundsDone, RequiredRounds)
	b.WriteString("## 下一步\n\n")
	var next []string
	for _, c := range a.Checks {
		if c.Status == CheckNotRun {
			next = append(next, "执行并取证："+c.ID+" "+c.Name)
		}
	}
	for _, d := range a.Defects {
		if !resolved(d) && d.Status != DefectAccepted {
			next = append(next, "闭环："+d.ID+"("+d.Severity+") "+d.Title)
		}
	}
	if v.RoundsDone < RequiredRounds {
		next = append(next, fmt.Sprintf("补足主动挖掘轮次（还差 %d 轮，视角必须不同）", RequiredRounds-v.RoundsDone))
	}
	if len(next) == 0 {
		b.WriteString("无待办；结论为 PASS。\n")
	}
	for _, s := range next {
		fmt.Fprintf(&b, "- %s\n", s)
	}
	return b.String()
}

func finalReport(a *Audit, v Verdict) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 最终质量验收报告\n\n## 概况\n\n- 审计: %s\n- 标题: %s\n- 范围: %s\n- 创建: %s\n- 更新: %s\n\n",
		a.ID, a.Title, orNone(a.Scope), a.CreatedAt, a.UpdatedAt)
	fmt.Fprintf(&b, "## 结论\n\n**%s**\n\n", v.Result)
	b.WriteString("结论由缺陷状态、回归证据、验收项与挖掘轮次推导，不由文档声明。\n\n")
	fmt.Fprintf(&b, "| 指标 | 值 |\n| --- | --- |\n")
	fmt.Fprintf(&b, "| 未闭环 P0/P1 | %d |\n| 未闭环 P2/P3 | %d |\n", v.OpenP0P1, v.OpenP2P3)
	fmt.Fprintf(&b, "| 验收项通过 | %d |\n| 验收项失败 | %d |\n| 验收项未执行 | %d |\n", v.ChecksPass, v.ChecksFail, v.ChecksNotRun)
	fmt.Fprintf(&b, "| 主动挖掘轮次 | %d/%d |\n\n", v.RoundsDone, RequiredRounds)
	if len(v.Blockers) > 0 {
		b.WriteString("## 阻塞项\n\n")
		for _, s := range v.Blockers {
			fmt.Fprintf(&b, "- %s\n", s)
		}
		b.WriteString("\n")
	}
	if len(v.Limitations) > 0 {
		b.WriteString("## 限制条件与已接受风险\n\n")
		for _, s := range v.Limitations {
			fmt.Fprintf(&b, "- %s\n", s)
		}
		b.WriteString("\n")
	}
	b.WriteString("## 交付物\n\n- BUGS_AND_RISKS.md\n- TEST_CASE_MATRIX.md\n- CODE_AUDIT_REPORT.md\n- RELEASE_CHECKLIST.md\n- QA_PROGRESS.md\n")
	return b.String()
}
