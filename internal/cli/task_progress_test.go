package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 验收标准与长程进度必须能通过 CLI 落盘，否则 checkpoint/resume 无法记录进展。
func TestTaskCriteriaAndProgressPersisted(t *testing.T) {
	root := realProject(t)
	r, code := runReal(t, "task", "new", "--title", "progress", "--level", "standard",
		"--paths", "src/", "--criteria", "Sum 正确,Max 边界正确", "--project", root, "--json")
	if code != ExitOK {
		t.Fatalf("task new failed: %+v", r)
	}
	id := r.TaskID
	criteria, ok := r.Details["acceptance_criteria"].([]any)
	if !ok || len(criteria) != 2 {
		t.Fatalf("acceptance_criteria not set: %+v", r.Details["acceptance_criteria"])
	}

	if _, code := runReal(t, "task", "checkpoint", "--id", id,
		"--completed", "step-1,step-2", "--remaining", "step-3",
		"--phase", "implementation", "--test-level", "L1",
		"--project", root, "--json"); code != ExitOK {
		t.Fatalf("checkpoint with progress failed: %d", code)
	}

	shown, code := runReal(t, "task", "show", "--id", id, "--project", root, "--json")
	if code != ExitOK {
		t.Fatalf("task show failed: %d", code)
	}
	if got := shown.Details["completed_items"].([]any); len(got) != 2 {
		t.Fatalf("completed_items not persisted: %+v", got)
	}
	if got := shown.Details["remaining_items"].([]any); len(got) != 1 {
		t.Fatalf("remaining_items not persisted: %+v", got)
	}
	if shown.Details["current_phase"] != "implementation" || shown.Details["test_level"] != "L1" {
		t.Fatalf("phase/test_level not persisted: %+v", shown.Details)
	}

	data, err := os.ReadFile(filepath.Join(root, ".vibecoding", "state", "tasks", id, "CHECKPOINT.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"step-1", "step-3", "implementation", "L1"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("CHECKPOINT.md missing %q", want)
		}
	}
}
