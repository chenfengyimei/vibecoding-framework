package cli

import (
	"flag"
	"io"
	"strings"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/config"
	"github.com/chenfengyimei/vibecoding-framework/internal/efficiency"
	"github.com/chenfengyimei/vibecoding-framework/internal/task"
)

func taskErrCode(err error) int {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "illegal transition"):
		return 7
	case strings.Contains(msg, "lease"), strings.Contains(msg, "rev conflict"), strings.Contains(msg, "lock busy"):
		return 8
	default:
		return classify(err)
	}
}

func failTask(stdout, stderr io.Writer, opts options, command string, err error) int {
	code := taskErrCode(err)
	return emit(stdout, stderr, opts, Result{Command: command, ErrorCode: code, Message: err.Error()}, code)
}

func cmdTask(opts options, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return emit(stdout, stderr, opts, Result{Command: "task", ErrorCode: ExitUsage, Message: "usage: vcf task new|show|list|transition|checkpoint|handoff|resume|board|archive"}, ExitUsage)
	}
	root := projectRoot(opts)
	sub := args[0]
	f := flag.NewFlagSet("task", flag.ContinueOnError)
	id := f.String("id", "", "任务 ID")
	title := f.String("title", "", "标题")
	level := f.String("level", "", "等级 quick|standard|deep（默认取 tasks.default_level）")
	priority := f.String("priority", "medium", "优先级")
	to := f.String("to", "", "目标状态")
	reason := f.String("reason", "", "原因")
	agent := f.String("agent", "agent", "Agent 名")
	machine := f.String("machine", "local", "设备名")
	from := f.String("from", "", "原 Agent")
	paths := f.String("paths", "", "归属路径白名单（逗号分隔）")
	criteria := f.String("criteria", "", "验收标准（逗号分隔）")
	completed := f.String("completed", "", "已完成项（逗号分隔）")
	remaining := f.String("remaining", "", "未完成项（逗号分隔）")
	phase := f.String("phase", "", "当前阶段")
	testLevel := f.String("test-level", "", "测试等级 L0–L4")
	if err := f.Parse(args[1:]); err != nil {
		return emit(stdout, stderr, opts, Result{Command: "task", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
	}

	cfg, _, err := config.Load(root)
	if err != nil {
		return fail(stdout, stderr, opts, "task", err)
	}
	if *level == "" {
		*level = cfg.Tasks.DefaultLevel
	}

	switch sub {
	case "new":
		t, err := task.New(root, *title, *level, *priority, *agent, *machine)
		if err != nil {
			return failTask(stdout, stderr, opts, "task", err)
		}
		if *paths != "" || *criteria != "" {
			t, err = task.Update(root, t.ID, func(tk *task.Task) {
				if *paths != "" {
					tk.OwnedPaths = strings.Split(*paths, ",")
				}
				if *criteria != "" {
					tk.AcceptanceCriteria = task.CriteriaFromTexts(strings.Split(*criteria, ","))
				}
			})
			if err != nil {
				return failTask(stdout, stderr, opts, "task", err)
			}
		}
		_ = task.Board(root)
		return emit(stdout, stderr, opts, Result{OK: true, Command: "task", TaskID: t.ID, Details: toMap(t)}, ExitOK)
	case "show":
		t, err := task.Load(root, *id)
		if err != nil {
			return failTask(stdout, stderr, opts, "task", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "task", TaskID: t.ID, Details: toMap(t)}, ExitOK)
	case "list":
		tasks, err := task.List(root)
		if err != nil {
			return failTask(stdout, stderr, opts, "task", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "task", Details: map[string]any{"count": len(tasks), "tasks": tasks}}, ExitOK)
	case "transition":
		t, err := task.Load(root, *id)
		if err != nil {
			return failTask(stdout, stderr, opts, "task", err)
		}
		from := t.Status
		if err := task.Transition(t, *to, *reason); err != nil {
			return failTask(stdout, stderr, opts, "task", err)
		}
		if err := task.Save(root, t, t.Rev-1); err != nil {
			return failTask(stdout, stderr, opts, "task", err)
		}
		recordStatusEvent(root, t.ID, *agent, from, t.Status)
		if cfg.Tasks.CheckpointOnPhaseEnd && phaseEnding(t.Status) {
			if t, err = task.Checkpoint(root, t.ID, *agent); err != nil {
				return failTask(stdout, stderr, opts, "task", err)
			}
		}
		_ = task.Board(root)
		return emit(stdout, stderr, opts, Result{OK: true, Command: "task", TaskID: t.ID, Details: toMap(t)}, ExitOK)
	case "checkpoint":
		if *paths != "" || *criteria != "" || *completed != "" || *remaining != "" || *phase != "" || *testLevel != "" {
			if _, err := task.Update(root, *id, func(tk *task.Task) {
				if *paths != "" {
					tk.OwnedPaths = strings.Split(*paths, ",")
				}
				if *criteria != "" {
					tk.AcceptanceCriteria = task.CriteriaFromTexts(strings.Split(*criteria, ","))
				}
				if *completed != "" {
					tk.CompletedItems = strings.Split(*completed, ",")
				}
				if *remaining != "" {
					tk.RemainingItems = strings.Split(*remaining, ",")
				}
				if *phase != "" {
					tk.CurrentPhase = *phase
				}
				if *testLevel != "" {
					tk.TestLevel = *testLevel
				}
			}); err != nil {
				return failTask(stdout, stderr, opts, "task", err)
			}
		}
		t, err := task.Checkpoint(root, *id, *agent)
		if err != nil {
			return failTask(stdout, stderr, opts, "task", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "task", TaskID: t.ID, Details: toMap(t)}, ExitOK)
	case "handoff":
		t, err := task.Handoff(root, *id, *from, *to)
		if err != nil {
			return failTask(stdout, stderr, opts, "task", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "task", TaskID: t.ID, Details: toMap(t)}, ExitOK)
	case "resume":
		info, err := task.Resume(root, *id)
		if err != nil {
			return failTask(stdout, stderr, opts, "task", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "task", TaskID: *id, Details: toMap(info)}, ExitOK)
	case "board":
		if err := task.Board(root); err != nil {
			return failTask(stdout, stderr, opts, "task", err)
		}
		return emit(stdout, stderr, opts, Result{OK: true, Command: "task", Details: map[string]any{"board": "state/WORKBOARD.md"}}, ExitOK)
	case "archive":
		t, err := task.Archive(root, *id)
		if err != nil {
			return failTask(stdout, stderr, opts, "task", err)
		}
		_ = task.Board(root)
		return emit(stdout, stderr, opts, Result{OK: true, Command: "task", TaskID: t.ID, Details: toMap(t)}, ExitOK)
	default:
		return emit(stdout, stderr, opts, Result{Command: "task", ErrorCode: ExitUsage, Message: "unknown subcommand: " + sub}, ExitUsage)
	}
}

// phaseEnding 标记一个开发阶段收尾的状态，用于 tasks.checkpoint_on_phase_end。
func phaseEnding(status string) bool {
	switch status {
	case task.StatusValidating, task.StatusReview, task.StatusIntegrating, task.StatusDone:
		return true
	}
	return false
}

func recordStatusEvent(root, id, holder, from, to string) {
	kind := ""
	switch {
	case to == task.StatusBlocked:
		kind = efficiency.KindBlock
	case from == task.StatusBlocked:
		kind = efficiency.KindUnblock
	}
	if kind != "" {
		efficiency.Record(root, efficiency.Event{Kind: kind, TaskID: id, Holder: holder, Detail: from + "->" + to})
	}
}

func cmdLease(opts options, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return emit(stdout, stderr, opts, Result{Command: "lease", ErrorCode: ExitUsage, Message: "usage: vcf lease acquire|renew|release"}, ExitUsage)
	}
	root := projectRoot(opts)
	sub := args[0]
	f := flag.NewFlagSet("lease", flag.ContinueOnError)
	id := f.String("id", "", "任务 ID")
	holder := f.String("holder", "agent", "持有者")
	minutes := f.Int("minutes", 0, "租约分钟（默认取 tasks.lease_minutes）")
	if err := f.Parse(args[1:]); err != nil {
		return emit(stdout, stderr, opts, Result{Command: "lease", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
	}
	cfg, _, err := config.Load(root)
	if err != nil {
		return fail(stdout, stderr, opts, "lease", err)
	}
	if *minutes == 0 {
		*minutes = cfg.Tasks.LeaseMinutes
	}
	var t *task.Task
	switch sub {
	case "acquire", "renew":
		// lease 与 collab claim 都建立所有权，必须共用同一份并行名额，
		// 否则换用 lease 就能绕过 agents.max_parallel。
		if err := efficiency.AcquireHolder(root, efficiency.ResourceAgent, cfg.Agents.MaxParallel, *holder, time.Duration(*minutes)*time.Minute); err != nil {
			return failTask(stdout, stderr, opts, "lease", err)
		}
		if sub == "acquire" {
			t, err = task.AcquireLease(root, *id, *holder, *minutes)
		} else {
			t, err = task.RenewLease(root, *id, *holder, *minutes)
		}
		if err != nil {
			efficiency.ReleaseHolder(root, efficiency.ResourceAgent, *holder)
		}
	case "release":
		t, err = task.ReleaseLease(root, *id, *holder)
		if err == nil {
			efficiency.ReleaseHolder(root, efficiency.ResourceAgent, *holder)
		}
	default:
		return emit(stdout, stderr, opts, Result{Command: "lease", ErrorCode: ExitUsage, Message: "unknown subcommand: " + sub}, ExitUsage)
	}
	if err != nil {
		return failTask(stdout, stderr, opts, "lease", err)
	}
	return emit(stdout, stderr, opts, Result{OK: true, Command: "lease", TaskID: t.ID, Details: toMap(t.Lease)}, ExitOK)
}
