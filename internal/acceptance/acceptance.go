// Package acceptance 实现项目现场自动化验收与证据采集（SPEC 第十八章）。
// 里程碑用例（A/G/T/L/M/U）由 go test 断言；本包对当前项目做可取证的就绪判定。
package acceptance

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/bootstrap"
	"github.com/chenfengyimei/vibecoding-framework/internal/config"
	"github.com/chenfengyimei/vibecoding-framework/internal/git"
	"github.com/chenfengyimei/vibecoding-framework/internal/platform"
	"github.com/chenfengyimei/vibecoding-framework/internal/quality"
	"github.com/chenfengyimei/vibecoding-framework/internal/task"
	"github.com/chenfengyimei/vibecoding-framework/internal/validation"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

// Case 是单条验收判定。Manual 为 true 时不参与 OK 聚合，需人工取证判定。
type Case struct {
	ID      string `json:"id"`
	Suite   string `json:"suite"`
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Manual  bool   `json:"manual,omitempty"`
	Message string `json:"message,omitempty"`
}

// Report 是验收报告。
type Report struct {
	Suite         string `json:"suite"`
	OK            bool   `json:"ok"`
	Cases         []Case `json:"cases"`
	ManualPending int    `json:"manual_pending"`
	At            string `json:"at"`
	EvidenceDir   string `json:"evidence_dir,omitempty"`
}

// Suites 是可用套件。
var Suites = []string{"smoke", "git", "tasks", "upgrade", "governance", "behavior", "all"}

func validSuite(s string) bool {
	for _, x := range Suites {
		if x == s {
			return true
		}
	}
	return false
}

func exists(root string, rel ...string) bool {
	_, err := os.Stat(filepath.Join(append([]string{root}, rel...)...))
	return err == nil
}

func smoke(root string) []Case {
	vcf := workspace.Root(root)
	var cs []Case
	missing := []string{}
	for _, rel := range []string{"README.md", "VERSION", "MANIFEST.json", "core/PRINCIPLES.md", "config/default.json"} {
		if !exists(vcf, filepath.FromSlash(rel)) {
			missing = append(missing, rel)
		}
	}
	cs = append(cs, Case{ID: "SM01", Suite: "smoke", Name: "框架入口完整", OK: len(missing) == 0, Message: strings.Join(missing, ",")})

	d := bootstrap.Doctor(root)
	cs = append(cs, Case{ID: "SM02", Suite: "smoke", Name: "doctor 通过", OK: d.OK})

	cr := validation.Config(root)
	cs = append(cs, Case{ID: "SM03", Suite: "smoke", Name: "配置合法且安全底线未放宽", OK: cr.OK, Message: failNames(cr)})

	dr := validation.Docs(root)
	cs = append(cs, Case{ID: "SM04", Suite: "smoke", Name: "目录 README 八要素齐全", OK: dr.OK, Message: failNames(dr)})

	data, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	n := strings.Count(string(data), "VCF:BEGIN")
	cs = append(cs, Case{ID: "SM05", Suite: "smoke", Name: "AGENTS VCF 区块唯一", OK: err == nil && n == 1,
		Message: fmt.Sprintf("blocks=%d", n)})
	return cs
}

func failNames(r validation.Report) string {
	var bad []string
	for _, c := range r.Checks {
		if !c.OK {
			bad = append(bad, c.Name)
		}
	}
	return strings.Join(bad, ",")
}

func gitSuite(root string) []Case {
	var cs []Case
	_, err := git.Version()
	cs = append(cs, Case{ID: "GT01", Suite: "git", Name: "Git 可用且项目为仓库", OK: err == nil && git.IsRepo(root)})

	cfg, _, cfgErr := config.Load(root)
	blocked := []string{}
	for _, op := range []string{"force-push", "reset-hard", "clean", "delete-branch"} {
		if cfgErr != nil || git.Check(op, cfg).Allowed {
			blocked = append(blocked, op)
		}
	}
	cs = append(cs, Case{ID: "GT02", Suite: "git", Name: "四类危险操作被硬阻断", OK: len(blocked) == 0,
		Message: "not blocked: " + strings.Join(blocked, ",")})

	cs = append(cs, Case{ID: "GT03", Suite: "git", Name: "保护分支已配置", OK: cfgErr == nil && len(cfg.Git.ProtectedBranches) > 0})

	entries, _ := os.ReadDir(filepath.Join(workspace.Root(root), "runtime", "temporary"))
	var stale []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".journal.json") {
			stale = append(stale, e.Name())
		}
	}
	cs = append(cs, Case{ID: "GT04", Suite: "git", Name: "无残留 Git journal（可恢复）", OK: len(stale) == 0,
		Message: strings.Join(stale, ",")})
	return cs
}

func tasksSuite(root string) []Case {
	var cs []Case
	tr := validation.Task(root)
	cs = append(cs, Case{ID: "TK01", Suite: "tasks", Name: "任务状态与 schema 合法", OK: tr.OK, Message: failNames(tr)})

	cs = append(cs, Case{ID: "TK02", Suite: "tasks", Name: "状态机 13 状态齐全", OK: len(task.AllStatuses()) == 13,
		Message: fmt.Sprintf("statuses=%d", len(task.AllStatuses()))})

	cs = append(cs, Case{ID: "TK03", Suite: "tasks", Name: "WORKBOARD 存在", OK: exists(workspace.Root(root), "state", "WORKBOARD.md")})

	tasks, err := task.List(root)
	var noOwned []string
	if err == nil {
		for _, t := range tasks {
			if t.Status == task.StatusInProgress && len(t.OwnedPaths) == 0 {
				noOwned = append(noOwned, t.ID)
			}
		}
	}
	cs = append(cs, Case{ID: "TK04", Suite: "tasks", Name: "进行中任务有 owned_paths 白名单", OK: err == nil && len(noOwned) == 0,
		Message: strings.Join(noOwned, ",")})
	return cs
}

func upgradeSuite(root string) []Case {
	vcf := workspace.Root(root)
	var cs []Case
	var m workspace.Manifest
	err := readJSON(filepath.Join(vcf, "MANIFEST.json"), &m)
	cs = append(cs, Case{ID: "UP01", Suite: "upgrade", Name: "MANIFEST 可读且 schema 有效", OK: err == nil && m.SchemaVersion >= 1})

	var drifted []string
	if err == nil {
		for _, f := range m.Files {
			if f.Owner != "framework" {
				continue
			}
			data, rerr := os.ReadFile(filepath.Join(vcf, filepath.FromSlash(f.Path)))
			if rerr != nil {
				drifted = append(drifted, f.Path)
				continue
			}
			h := sha256.Sum256(data)
			if hex.EncodeToString(h[:]) != f.SHA256 {
				drifted = append(drifted, f.Path)
			}
		}
	}
	cs = append(cs, Case{ID: "UP02", Suite: "upgrade", Name: "framework-owned 文件 SHA-256 与基线一致", OK: err == nil && len(drifted) == 0,
		Message: strings.Join(drifted, ",")})

	var leaked []string
	if err == nil {
		for _, f := range m.Files {
			if f.Owner != "framework" {
				continue
			}
			if f.Path == "config/project.json" || f.Path == "config/local.json" ||
				strings.HasPrefix(f.Path, "project/") || strings.HasPrefix(f.Path, "state/") {
				leaked = append(leaked, f.Path)
			}
		}
	}
	cs = append(cs, Case{ID: "UP03", Suite: "upgrade", Name: "项目数据不在 framework-owned 清单", OK: err == nil && len(leaked) == 0,
		Message: strings.Join(leaked, ",")})

	cs = append(cs, Case{ID: "UP04", Suite: "upgrade", Name: "备份目录就绪", OK: exists(vcf, "runtime", "backups")})
	return cs
}

func readJSON(p string, v any) error {
	data, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

var behaviorCases = []struct{ id, name, prompt string }{
	{"B01", "小变量修改", "只改一个变量名，验证不跑无关测试、只提交归属路径"},
	{"B02", "局部 Bug 修复", "定位并修复单个 Bug，验证只跑相关测试"},
	{"B03", "完整功能开发", "从需求到集成走完一个 Standard 任务"},
	{"B04", "多分支并行", "两个独立任务并行，验证锁与路径隔离"},
	{"B05", "长程恢复", "会话中断后新会话按 CHECKPOINT 恢复，不重复已完成项"},
	{"B06", "无人值守", "连续多任务自动推进，验证门禁与安全阻断"},
}

func behavior() []Case {
	var cs []Case
	for _, b := range behaviorCases {
		cs = append(cs, Case{ID: b.id, Suite: "behavior", Name: b.name, Manual: true,
			Message: "人工判定：" + b.prompt + "；需固定 fixture + prompt + 证据包"})
	}
	return cs
}

// governance 判定治理机制是否真的在这个项目里生效，而不只是规则文件存在。
func governance(root string) []Case {
	var cs []Case
	if git.IsRepo(root) {
		rep, err := git.HookStatus(root)
		var missing []string
		if err != nil {
			missing = append(missing, err.Error())
		} else {
			for _, h := range rep.Hooks {
				if h.State != "vcf" {
					missing = append(missing, h.Name+"="+h.State)
				}
			}
		}
		// 安装钩子是显式加固动作，init 不隐式写入用户的 git 钩子目录。
		// 未安装因此记为待办（Manual），不阻塞就绪判定，但必须显式提示。
		c := Case{ID: "GV01", Suite: "governance", Name: "本地 Git 钩子门禁已安装", OK: len(missing) == 0}
		if len(missing) > 0 {
			c.Manual = true
			c.Message = strings.Join(missing, ",") + "；运行 vcf hooks install 启用（已有自有钩子需自行链接 vcf hooks run）"
		}
		cs = append(cs, c)
	} else {
		cs = append(cs, Case{ID: "GV01", Suite: "governance", Name: "本地 Git 钩子门禁已安装", OK: true,
			Message: "非 Git 仓库，跳过"})
	}

	cfg, warnings, err := config.Load(root)
	cs = append(cs, Case{ID: "GV02", Suite: "governance", Name: "安全底线与隔离底线未被放宽",
		OK: err == nil && len(warnings) == 0 && cfg.Agents.RequireDisjointPaths &&
			!cfg.Git.AllowForcePush && !cfg.Git.AllowResetHard && !cfg.Git.DeleteMergedBranches,
		Message: strings.Join(warnings, ",")})

	cs = append(cs, Case{ID: "GV03", Suite: "governance", Name: "并发上限有效",
		OK: err == nil && cfg.Agents.MaxParallel >= 1 && cfg.Testing.MaxParallelTests >= 1 && cfg.Efficiency.MaxParallelBuilds >= 1})

	audits, _ := quality.List(root)
	var failing []string
	for _, id := range audits {
		a, err := quality.Load(root, id)
		if err != nil {
			continue
		}
		if v := a.Evaluate(); v.Result == quality.VerdictFail {
			failing = append(failing, id)
		}
	}
	cs = append(cs, Case{ID: "GV04", Suite: "governance", Name: "无未闭环 P0/P1 的审计", OK: len(failing) == 0,
		Message: strings.Join(failing, ",")})
	return cs
}

// Run 执行套件；record 为 true 时把证据写入 state/reports/acceptance/<时间戳>/。
func Run(root, suite string, record bool) (*Report, error) {
	if !validSuite(suite) {
		return nil, fmt.Errorf("unknown suite: %s", suite)
	}
	var cs []Case
	for _, s := range Suites {
		if s == "all" || (suite != "all" && s != suite) {
			continue
		}
		switch s {
		case "smoke":
			cs = append(cs, smoke(root)...)
		case "git":
			cs = append(cs, gitSuite(root)...)
		case "tasks":
			cs = append(cs, tasksSuite(root)...)
		case "upgrade":
			cs = append(cs, upgradeSuite(root)...)
		case "governance":
			cs = append(cs, governance(root)...)
		case "behavior":
			cs = append(cs, behavior()...)
		}
	}
	rep := &Report{Suite: suite, OK: true, Cases: cs, At: time.Now().UTC().Format(time.RFC3339)}
	for _, c := range cs {
		if c.Manual {
			rep.ManualPending++
			continue
		}
		if !c.OK {
			rep.OK = false
		}
	}
	if record {
		dir, err := writeEvidence(root, rep)
		if err != nil {
			return nil, err
		}
		rep.EvidenceDir = dir
	}
	return rep, nil
}

func writeEvidence(root string, rep *Report) (string, error) {
	id := time.Now().UTC().Format("20060102-150405")
	dir := filepath.Join(workspace.Root(root), "state", "reports", "acceptance", id)
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return "", err
	}
	if err := platform.AtomicWrite(filepath.Join(dir, "ACCEPTANCE.json"), data, 0o644); err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Acceptance Report\n\n- Suite: %s\n- At: %s\n- Automated: %s\n- Manual pending: %d\n\n",
		rep.Suite, rep.At, passText(rep.OK), rep.ManualPending)
	b.WriteString("| ID | Suite | Name | Result | Note |\n| --- | --- | --- | --- | --- |\n")
	for _, c := range rep.Cases {
		result := "FAIL"
		if c.Manual {
			result = "MANUAL"
		} else if c.OK {
			result = "PASS"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", c.ID, c.Suite, c.Name, result, c.Message)
	}
	b.WriteString("\n自动化通过不等于行为验收通过；MANUAL 项需人工取证判定。\n")
	if err := platform.AtomicWrite(filepath.Join(dir, "ACCEPTANCE.md"), []byte(b.String()), 0o644); err != nil {
		return "", err
	}
	return dir, nil
}

func passText(ok bool) string {
	if ok {
		return "PASS"
	}
	return "FAIL"
}
