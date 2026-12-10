package task

import (
	"fmt"
	"time"
)

// activeStatuses 是可进入 BLOCKED 的活动状态。
var activeStatuses = map[string]bool{
	StatusAnalyzing: true, StatusPlanned: true, StatusReady: true,
	StatusInProgress: true, StatusValidating: true, StatusReview: true, StatusIntegrating: true,
}

// transitions 是 SPEC §7.4 的显式转换表。
var transitions = map[string]map[string]bool{
	StatusNew:         {StatusAnalyzing: true},
	StatusAnalyzing:   {StatusPlanned: true, StatusBlocked: true},
	StatusPlanned:     {StatusReady: true},
	StatusReady:       {StatusInProgress: true},
	StatusInProgress:  {StatusValidating: true},
	StatusValidating:  {StatusInProgress: true, StatusReview: true},
	StatusReview:      {StatusInProgress: true, StatusIntegrating: true},
	StatusIntegrating: {StatusDone: true},
	StatusFailed:      {StatusInProgress: true},
	StatusDone:        {StatusArchived: true},
}

// CanTransition 判断状态转换是否合法（含动态规则）。
func CanTransition(from, to string) bool {
	if transitions[from][to] {
		return true
	}
	if to == StatusBlocked && activeStatuses[from] {
		return true
	}
	if from == StatusBlocked && activeStatuses[to] {
		return true
	}
	if to == StatusCancelled && from != StatusDone && from != StatusArchived && from != StatusCancelled {
		return true
	}
	return false
}

// Transition 执行合法转换，更新历史、rev 与时间戳；非法返回错误（调用方映射退出码 7）。
func Transition(t *Task, to, reason string) error {
	if !CanTransition(t.Status, to) {
		return fmt.Errorf("illegal transition %s -> %s", t.Status, to)
	}
	now := time.Now().UTC()
	t.StatusHistory = append(t.StatusHistory, StatusChange{
		From: t.Status, To: to, At: now, Reason: reason, Rev: t.Rev + 1,
	})
	t.Status = to
	t.Rev++
	t.UpdatedAt = now
	if to == StatusBlocked && reason != "" {
		t.Blockers = append(t.Blockers, reason)
	}
	return nil
}

// AllStatuses 返回全部 13 个状态（供测试矩阵）。
func AllStatuses() []string {
	return []string{
		StatusNew, StatusAnalyzing, StatusPlanned, StatusReady, StatusInProgress,
		StatusBlocked, StatusValidating, StatusReview, StatusIntegrating,
		StatusDone, StatusFailed, StatusCancelled, StatusArchived,
	}
}
