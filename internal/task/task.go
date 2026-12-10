// Package task 实现 S06 长程任务：task.json 权威状态、状态机、租约、检查点与恢复。
package task

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/persistence"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

// 任务状态（SPEC §7.3）。
const (
	StatusNew         = "NEW"
	StatusAnalyzing   = "ANALYZING"
	StatusPlanned     = "PLANNED"
	StatusReady       = "READY"
	StatusInProgress  = "IN_PROGRESS"
	StatusBlocked     = "BLOCKED"
	StatusValidating  = "VALIDATING"
	StatusReview      = "REVIEW"
	StatusIntegrating = "INTEGRATING"
	StatusDone        = "DONE"
	StatusFailed      = "FAILED"
	StatusCancelled   = "CANCELLED"
	StatusArchived    = "ARCHIVED"
)

// 任务等级。
const (
	LevelQuick    = "quick"
	LevelStandard = "standard"
	LevelDeep     = "deep"
)

// Owner 是任务所有者。
type Owner struct {
	Agent    string `json:"agent"`
	Machine  string `json:"machine"`
	Worktree string `json:"worktree,omitempty"`
}

// Lease 是任务租约。
type Lease struct {
	Holder      string    `json:"holder,omitempty"`
	HeartbeatAt time.Time `json:"heartbeat_at,omitempty"`
	ExpiresAt   time.Time `json:"expires_at,omitempty"`
}

// AcceptanceCriterion 是验收标准。
type AcceptanceCriterion struct {
	ID       string `json:"id"`
	Text     string `json:"text"`
	Verified bool   `json:"verified"`
}

// StatusChange 记录状态转换历史。
type StatusChange struct {
	From   string    `json:"from"`
	To     string    `json:"to"`
	At     time.Time `json:"at"`
	Reason string    `json:"reason,omitempty"`
	Rev    int       `json:"rev"`
}

// Task 是机器可读的唯一权威任务状态（SPEC §7.2）。
type Task struct {
	SchemaVersion      int                   `json:"schema_version"`
	ID                 string                `json:"id"`
	Title              string                `json:"title"`
	Level              string                `json:"level"`
	Status             string                `json:"status"`
	Priority           string                `json:"priority"`
	CreatedAt          time.Time             `json:"created_at"`
	UpdatedAt          time.Time             `json:"updated_at"`
	Rev                int                   `json:"rev"`
	Owner              Owner                 `json:"owner"`
	Lease              Lease                 `json:"lease"`
	Branch             string                `json:"branch,omitempty"`
	BaseBranch         string                `json:"base_branch,omitempty"`
	BaseCommit         string                `json:"base_commit,omitempty"`
	TargetBranch       string                `json:"target_branch,omitempty"`
	WorktreePath       string                `json:"worktree_path,omitempty"`
	Dependencies       []string              `json:"dependencies"`
	AcceptanceCriteria []AcceptanceCriterion `json:"acceptance_criteria"`
	CompletedItems     []string              `json:"completed_items"`
	RemainingItems     []string              `json:"remaining_items"`
	Blockers           []string              `json:"blockers"`
	CurrentPhase       string                `json:"current_phase,omitempty"`
	TestLevel          string                `json:"test_level,omitempty"`
	OwnedPaths         []string              `json:"owned_paths"`
	Commits            []string              `json:"commits"`
	TestEvidenceRefs   []string              `json:"test_evidence_refs"`
	StatusHistory      []StatusChange        `json:"status_history"`
	LastCheckpoint     string                `json:"last_checkpoint,omitempty"`
}

// Dir 返回任务状态根目录。
func Dir(root string) string { return filepath.Join(workspace.Root(root), "state", "tasks") }

// Path 返回某任务 task.json 路径。
func Path(root, id string) string { return filepath.Join(Dir(root), id, "task.json") }

// Update 在 rev 乐观并发下修改任务字段；fn 只负责赋值。
func Update(root, id string, fn func(*Task)) (*Task, error) {
	t, err := Load(root, id)
	if err != nil {
		return nil, err
	}
	fn(t)
	t.Rev++
	t.UpdatedAt = time.Now().UTC()
	if err := Save(root, t, t.Rev-1); err != nil {
		return nil, err
	}
	return t, nil
}

// SetOwnedPaths 设置检查点提交白名单（SPEC §7.3 owned_paths）。
func SetOwnedPaths(root, id string, paths []string) (*Task, error) {
	return Update(root, id, func(t *Task) { t.OwnedPaths = paths })
}

// CriteriaFromTexts 把逗号分隔文本转为验收标准（AC1..ACn）。
func CriteriaFromTexts(texts []string) []AcceptanceCriterion {
	out := make([]AcceptanceCriterion, 0, len(texts))
	for i, s := range texts {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		out = append(out, AcceptanceCriterion{ID: fmt.Sprintf("AC%d", i+1), Text: s})
	}
	return out
}

// New 创建任务并持久化，状态 NEW。
func New(root, title, level, priority, agent, machine string) (*Task, error) {
	if !validLevel(level) {
		return nil, fmt.Errorf("invalid level: %s", level)
	}
	if strings.TrimSpace(title) == "" {
		return nil, fmt.Errorf("title required")
	}
	id, err := nextID(root)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	t := &Task{
		SchemaVersion:      persistence.CurrentSchemaVersion,
		ID:                 id,
		Title:              title,
		Level:              level,
		Status:             StatusNew,
		Priority:           priority,
		CreatedAt:          now,
		UpdatedAt:          now,
		Rev:                1,
		Owner:              Owner{Agent: agent, Machine: machine},
		Dependencies:       []string{},
		AcceptanceCriteria: []AcceptanceCriterion{},
		CompletedItems:     []string{},
		RemainingItems:     []string{},
		Blockers:           []string{},
		OwnedPaths:         []string{},
		Commits:            []string{},
		TestEvidenceRefs:   []string{},
		StatusHistory:      []StatusChange{{From: "", To: StatusNew, At: now, Rev: 1}},
	}
	if err := Save(root, t, 0); err != nil {
		return nil, err
	}
	if err := EnsureDocs(root, t); err != nil {
		return nil, err
	}
	return t, nil
}

func validLevel(l string) bool {
	return l == LevelQuick || l == LevelStandard || l == LevelDeep
}

func nextID(root string) (string, error) {
	date := time.Now().UTC().Format("20060102")
	prefix := "TASK-" + date + "-"
	max := 0
	entries, err := os.ReadDir(Dir(root))
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, prefix) {
			n, err := strconv.Atoi(strings.TrimPrefix(name, prefix))
			if err == nil && n > max {
				max = n
			}
		}
	}
	return fmt.Sprintf("%s%03d", prefix, max+1), nil
}
