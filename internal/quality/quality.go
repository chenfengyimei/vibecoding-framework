// Package quality 实现 S09 终局质量审计：缺陷分级登记、验收项证据与机器判定的验收结论。
// 结论由数据推导，不能由文档声明——这是 SPEC 第十九章"不得用文档完成度代替功能完成度"的落地。
package quality

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/persistence"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

// 缺陷严重等级。
const (
	P0 = "P0" // 致命：阻止发布
	P1 = "P1" // 高：必须修复并回归
	P2 = "P2" // 中：尽可能修复，否则明确接受风险
	P3 = "P3" // 低：纳入收尾清单
)

// 缺陷状态。
const (
	DefectOpen     = "open"
	DefectFixed    = "fixed"
	DefectAccepted = "accepted" // 明确接受风险，必须有理由
)

// 验收项状态。
const (
	CheckPass   = "pass"
	CheckFail   = "fail"
	CheckNotRun = "not_run"
	CheckNA     = "na"
)

// 回归结论。
const (
	RegressionPass   = "pass"
	RegressionFail   = "fail"
	RegressionNotRun = "not_run"
)

// 验收结论。
const (
	VerdictPass        = "PASS"
	VerdictConditional = "CONDITIONAL PASS"
	VerdictFail        = "FAIL"
)

// Defect 是一条缺陷记录，字段对齐终局审计要求。
type Defect struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Severity    string `json:"severity"`
	Module      string `json:"module,omitempty"`
	Location    string `json:"location,omitempty"`
	Description string `json:"description,omitempty"`
	Repro       string `json:"repro,omitempty"`
	Expected    string `json:"expected,omitempty"`
	Actual      string `json:"actual,omitempty"`
	RootCause   string `json:"root_cause,omitempty"`
	Fix         string `json:"fix,omitempty"`
	Status      string `json:"status"`
	Regression  string `json:"regression"`
	RiskNote    string `json:"risk_note,omitempty"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// Check 是一条验收项。not_run 与 na 必须写明原因，不得静默视为通过。
type Check struct {
	ID       string `json:"id"`
	Category string `json:"category"`
	Name     string `json:"name"`
	Status   string `json:"status"`
	Evidence string `json:"evidence,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

// Round 是一轮主动缺陷挖掘。三轮必须视角不同，不能重复跑同一批测试。
type Round struct {
	Index    int      `json:"index"`
	Focus    string   `json:"focus"`
	Findings []string `json:"findings"`
	At       string   `json:"at"`
}

// Audit 是一次终局审计的权威状态。
type Audit struct {
	SchemaVersion int      `json:"schema_version"`
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	Scope         string   `json:"scope,omitempty"`
	Phase         string   `json:"phase"`
	CreatedAt     string   `json:"created_at"`
	UpdatedAt     string   `json:"updated_at"`
	Defects       []Defect `json:"defects"`
	Checks        []Check  `json:"checks"`
	Rounds        []Round  `json:"rounds"`
	Features      []string `json:"features"`
}

// Verdict 是机器判定的结论与限制条件。
type Verdict struct {
	Result       string   `json:"result"`
	Blockers     []string `json:"blockers"`
	Limitations  []string `json:"limitations"`
	OpenP0P1     int      `json:"open_p0p1"`
	OpenP2P3     int      `json:"open_p2p3"`
	ChecksPass   int      `json:"checks_pass"`
	ChecksFail   int      `json:"checks_fail"`
	ChecksNotRun int      `json:"checks_not_run"`
	RoundsDone   int      `json:"rounds_done"`
}

// RequiredRounds 是终局审计要求的最少交叉验证轮次。
const RequiredRounds = 3

// seedChecks 是验收清单基线，覆盖功能/代码/安全/稳定性/发布五类。
// 初始全部 not_run：不记录证据就永远拿不到 PASS。
func seedChecks() []Check {
	defs := []struct{ id, cat, name string }{
		{"F01", "功能", "已建立完整功能清单"},
		{"F02", "功能", "核心用户流程全部通过"},
		{"F03", "功能", "关键异常流程已测试"},
		{"F04", "功能", "关键状态转换与数据持久化正确"},
		{"C01", "代码", "构建成功"},
		{"C02", "代码", "静态检查与类型检查通过"},
		{"C03", "代码", "核心逻辑具备测试覆盖"},
		{"C04", "代码", "无已确认的严重资源泄漏"},
		{"S01", "安全", "认证与权限控制正确"},
		{"S02", "安全", "敏感信息得到保护"},
		{"S03", "安全", "主要安全风险已检查"},
		{"R01", "稳定性", "关键并发场景通过"},
		{"R02", "稳定性", "中断与恢复机制正常"},
		{"D01", "发布", "干净环境构建通过"},
		{"D02", "发布", "发布产物完整且版本正确"},
		{"D03", "发布", "回滚方案明确并验证"},
		{"D04", "发布", "用户文档完整"},
	}
	out := make([]Check, 0, len(defs))
	for _, d := range defs {
		out = append(out, Check{ID: d.id, Category: d.cat, Name: d.name, Status: CheckNotRun})
	}
	return out
}

// Dir 返回审计状态根目录。
func Dir(root string) string { return filepath.Join(workspace.Root(root), "state", "audits") }

// Path 返回某审计的 audit.json 路径。
func Path(root, id string) string { return filepath.Join(Dir(root), id, "audit.json") }

// New 创建审计并落盘。
func New(root, title, scope string) (*Audit, error) {
	if strings.TrimSpace(title) == "" {
		return nil, fmt.Errorf("title required")
	}
	id, err := nextID(root)
	if err != nil {
		return nil, err
	}
	if err := workspace.EnsureAuditsDir(root); err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	a := &Audit{
		SchemaVersion: persistence.CurrentSchemaVersion,
		ID:            id, Title: title, Scope: scope,
		Phase: "survey", CreatedAt: now, UpdatedAt: now,
		Defects: []Defect{}, Checks: seedChecks(), Rounds: []Round{}, Features: []string{},
	}
	if err := Save(root, a); err != nil {
		return nil, err
	}
	return a, nil
}

func nextID(root string) (string, error) {
	prefix := "AUDIT-" + time.Now().UTC().Format("20060102") + "-"
	max := 0
	entries, err := os.ReadDir(Dir(root))
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), prefix) {
			var n int
			if _, err := fmt.Sscanf(strings.TrimPrefix(e.Name(), prefix), "%d", &n); err == nil && n > max {
				max = n
			}
		}
	}
	return fmt.Sprintf("%s%03d", prefix, max+1), nil
}

// Load 读取审计。
func Load(root, id string) (*Audit, error) {
	var a Audit
	if err := persistence.ReadJSON(Path(root, id), &a); err != nil {
		return nil, err
	}
	return &a, nil
}

// Save 落盘审计。
func Save(root string, a *Audit) error {
	a.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	return persistence.WriteJSON(Path(root, a.ID), a, 0o644)
}

// List 返回全部审计 ID。
func List(root string) ([]string, error) {
	entries, err := os.ReadDir(Dir(root))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}

// ValidSeverity 校验等级。
func ValidSeverity(s string) bool { return s == P0 || s == P1 || s == P2 || s == P3 }

// validateDefect 校验缺陷字段。非法枚举必须在写入时拒绝：Evaluate 把未知等级
// 归入 P2/P3，若允许写入，改一个字段就能把 P0 降级绕过门禁。
func validateDefect(d Defect) error {
	if !ValidSeverity(d.Severity) {
		return fmt.Errorf("invalid severity %q (want P0/P1/P2/P3)", d.Severity)
	}
	switch d.Status {
	case DefectOpen, DefectFixed, DefectAccepted:
	default:
		return fmt.Errorf("invalid status %q (want open/fixed/accepted)", d.Status)
	}
	switch d.Regression {
	case RegressionPass, RegressionFail, RegressionNotRun:
	default:
		return fmt.Errorf("invalid regression %q (want pass/fail/not_run)", d.Regression)
	}
	if d.Status == DefectAccepted {
		if d.Severity == P0 || d.Severity == P1 {
			return fmt.Errorf("%s cannot be risk-accepted; fix it and record a passing regression", d.Severity)
		}
		if strings.TrimSpace(d.RiskNote) == "" {
			return fmt.Errorf("accepting a risk requires a note")
		}
	}
	return nil
}

// AddDefect 登记缺陷。
func (a *Audit) AddDefect(d Defect) error {
	if strings.TrimSpace(d.Title) == "" {
		return fmt.Errorf("defect title required")
	}
	if d.Status == "" {
		d.Status = DefectOpen
	}
	if d.Regression == "" {
		d.Regression = RegressionNotRun
	}
	if err := validateDefect(d); err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	d.ID = fmt.Sprintf("BUG-%03d", len(a.Defects)+1)
	d.CreatedAt, d.UpdatedAt = now, now
	a.Defects = append(a.Defects, d)
	return nil
}

// UpdateDefect 修改缺陷状态与回归结论。校验作用于改后副本，非法则整条不落盘。
func (a *Audit) UpdateDefect(id string, fn func(*Defect)) error {
	for i := range a.Defects {
		if a.Defects[i].ID == id {
			next := a.Defects[i]
			fn(&next)
			if err := validateDefect(next); err != nil {
				return err
			}
			next.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			a.Defects[i] = next
			return nil
		}
	}
	return fmt.Errorf("defect %s not found", id)
}

// SetCheck 记录验收项结论。pass 必须带证据；not_run/na 必须带原因。
func (a *Audit) SetCheck(id, status, evidence, reason string) error {
	switch status {
	case CheckPass, CheckFail, CheckNotRun, CheckNA:
	default:
		return fmt.Errorf("invalid check status %q", status)
	}
	if status == CheckPass && strings.TrimSpace(evidence) == "" {
		return fmt.Errorf("check %s marked pass requires evidence", id)
	}
	if (status == CheckNotRun || status == CheckNA) && strings.TrimSpace(reason) == "" {
		return fmt.Errorf("check %s marked %s requires a reason", id, status)
	}
	for i := range a.Checks {
		if a.Checks[i].ID == id {
			a.Checks[i].Status = status
			a.Checks[i].Evidence = evidence
			a.Checks[i].Reason = reason
			return nil
		}
	}
	return fmt.Errorf("check %s not found", id)
}

// AddRound 记录一轮主动挖掘。同一视角不得重复计轮。
func (a *Audit) AddRound(focus string, findings []string) error {
	focus = strings.TrimSpace(focus)
	if focus == "" {
		return fmt.Errorf("round focus required")
	}
	for _, r := range a.Rounds {
		if strings.EqualFold(r.Focus, focus) {
			return fmt.Errorf("round focus %q already recorded; rounds must use different perspectives", focus)
		}
	}
	a.Rounds = append(a.Rounds, Round{
		Index: len(a.Rounds) + 1, Focus: focus, Findings: findings,
		At: time.Now().UTC().Format(time.RFC3339),
	})
	return nil
}

// resolved 判断缺陷是否真正闭环。声称已修复但无回归证据不算解决。
func resolved(d Defect) bool {
	return d.Status == DefectFixed && d.Regression == RegressionPass
}

// Evaluate 由数据推导验收结论。
func (a *Audit) Evaluate() Verdict {
	v := Verdict{Blockers: []string{}, Limitations: []string{}}
	for _, d := range a.Defects {
		if resolved(d) {
			continue
		}
		if d.Status == DefectAccepted {
			v.Limitations = append(v.Limitations, fmt.Sprintf("%s(%s) 风险已接受：%s", d.ID, d.Severity, d.RiskNote))
			if d.Severity == P0 || d.Severity == P1 {
				v.Blockers = append(v.Blockers, fmt.Sprintf("%s 是 %s，不接受风险豁免", d.ID, d.Severity))
				v.OpenP0P1++
			}
			continue
		}
		if d.Severity == P0 || d.Severity == P1 {
			v.OpenP0P1++
			note := ""
			if d.Status == DefectFixed && d.Regression != RegressionPass {
				note = fmt.Sprintf("（已修复但回归=%s）", d.Regression)
			}
			v.Blockers = append(v.Blockers, fmt.Sprintf("%s(%s) 未闭环%s", d.ID, d.Severity, note))
		} else {
			v.OpenP2P3++
			v.Limitations = append(v.Limitations, fmt.Sprintf("%s(%s) 未闭环", d.ID, d.Severity))
		}
	}
	for _, c := range a.Checks {
		switch c.Status {
		case CheckPass:
			v.ChecksPass++
		case CheckFail:
			v.ChecksFail++
			v.Blockers = append(v.Blockers, fmt.Sprintf("验收项 %s %s 失败", c.ID, c.Name))
		case CheckNotRun:
			v.ChecksNotRun++
			note := fmt.Sprintf("验收项 %s 未执行", c.ID)
			if c.Reason != "" {
				note += "：" + c.Reason
			}
			v.Limitations = append(v.Limitations, note)
		}
	}
	v.RoundsDone = len(a.Rounds)
	if v.RoundsDone < RequiredRounds {
		v.Limitations = append(v.Limitations, fmt.Sprintf("主动挖掘仅 %d/%d 轮", v.RoundsDone, RequiredRounds))
	}
	switch {
	case len(v.Blockers) > 0:
		v.Result = VerdictFail
	case len(v.Limitations) > 0:
		v.Result = VerdictConditional
	default:
		v.Result = VerdictPass
	}
	return v
}
