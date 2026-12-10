package task

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTransitionMatrix(t *testing.T) {
	statuses := AllStatuses()
	if len(statuses) != 13 {
		t.Fatalf("expected 13 statuses, got %d", len(statuses))
	}
	legal := map[[2]string]bool{
		{StatusNew, StatusAnalyzing}:         true,
		{StatusAnalyzing, StatusPlanned}:     true,
		{StatusPlanned, StatusReady}:         true,
		{StatusReady, StatusInProgress}:      true,
		{StatusInProgress, StatusValidating}: true,
		{StatusValidating, StatusReview}:     true,
		{StatusValidating, StatusInProgress}: true,
		{StatusReview, StatusIntegrating}:    true,
		{StatusReview, StatusInProgress}:     true,
		{StatusIntegrating, StatusDone}:      true,
		{StatusDone, StatusArchived}:         true,
		{StatusFailed, StatusInProgress}:     true,
	}
	for _, from := range statuses {
		for _, to := range statuses {
			got := CanTransition(from, to)
			want := legal[[2]string{from, to}]
			if to == StatusBlocked && activeStatuses[from] {
				want = true
			}
			if from == StatusBlocked && activeStatuses[to] {
				want = true
			}
			if to == StatusCancelled && from != StatusDone && from != StatusArchived && from != StatusCancelled {
				want = true
			}
			if got != want {
				t.Errorf("CanTransition(%s,%s)=%v want %v", from, to, got, want)
			}
		}
	}
}

func TestTransitionUpdatesHistory(t *testing.T) {
	tk := &Task{Status: StatusNew, Rev: 1}
	if err := Transition(tk, StatusAnalyzing, "start"); err != nil {
		t.Fatal(err)
	}
	if tk.Status != StatusAnalyzing || tk.Rev != 2 || len(tk.StatusHistory) != 1 {
		t.Fatalf("transition state wrong: %+v", tk)
	}
	if err := Transition(tk, StatusDone, "skip"); err == nil {
		t.Fatal("expected illegal transition error")
	}
}

func newTestTask(t *testing.T, root, level string) *Task {
	t.Helper()
	tk, err := New(root, "demo", level, "medium", "agentA", "win")
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

func TestNewLoadAndDocs(t *testing.T) {
	root := t.TempDir()
	tk := newTestTask(t, root, LevelDeep)
	if tk.Status != StatusNew || tk.Rev != 1 {
		t.Fatalf("new task wrong: %+v", tk)
	}
	loaded, err := Load(root, tk.ID)
	if err != nil || loaded.ID != tk.ID {
		t.Fatalf("load: %v", err)
	}
	for _, name := range []string{"TASK.md", "PLAN.md", "PROGRESS.md", "CHECKPOINT.md", "VALIDATION.md", "HANDOFF.md", "REPORT.md", "DECISIONS.md"} {
		if _, err := os.Stat(filepath.Join(Dir(root), tk.ID, name)); err != nil {
			t.Errorf("deep task missing %s", name)
		}
	}
}

func TestRevConflict(t *testing.T) {
	root := t.TempDir()
	tk := newTestTask(t, root, LevelQuick)
	tk.Rev++
	if err := Save(root, tk, 99); err == nil {
		t.Fatal("expected rev conflict")
	}
}

func TestLease(t *testing.T) {
	root := t.TempDir()
	tk := newTestTask(t, root, LevelQuick)
	if _, err := AcquireLease(root, tk.ID, "A", 60); err != nil {
		t.Fatal(err)
	}
	if _, err := AcquireLease(root, tk.ID, "B", 60); err == nil {
		t.Fatal("expected lease busy")
	}
	if _, err := RenewLease(root, tk.ID, "A", 60); err != nil {
		t.Fatal(err)
	}
	if _, err := RenewLease(root, tk.ID, "B", 60); err == nil {
		t.Fatal("non-holder renew should fail")
	}
	if _, err := ReleaseLease(root, tk.ID, "A"); err != nil {
		t.Fatal(err)
	}
	if _, err := AcquireLease(root, tk.ID, "B", 60); err != nil {
		t.Fatalf("acquire after release: %v", err)
	}
}

func advance(t *testing.T, root string, tk *Task, to string) {
	t.Helper()
	if err := Transition(tk, to, ""); err != nil {
		t.Fatal(err)
	}
	if err := Save(root, tk, tk.Rev-1); err != nil {
		t.Fatal(err)
	}
}

func TestCheckpointHandoffResumeBoardArchive(t *testing.T) {
	root := t.TempDir()
	tk := newTestTask(t, root, LevelDeep)

	if _, err := Checkpoint(root, tk.ID, "agentA"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(Dir(root), tk.ID, "CHECKPOINT.md")); err != nil {
		t.Fatal("checkpoint file missing")
	}

	tk, err := Handoff(root, tk.ID, "agentA", "agentB")
	if err != nil || tk.Owner.Agent != "agentB" {
		t.Fatalf("handoff: %v owner=%s", err, tk.Owner.Agent)
	}

	info, err := Resume(root, tk.ID)
	if err != nil || !info.CheckpointExists {
		t.Fatalf("resume: %v checkpoint=%v", err, info.CheckpointExists)
	}

	for _, to := range []string{StatusAnalyzing, StatusPlanned, StatusReady, StatusInProgress, StatusValidating, StatusReview, StatusIntegrating, StatusDone} {
		advance(t, root, tk, to)
	}
	if err := Board(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(Dir(root), "..", "WORKBOARD.md")); err != nil {
		t.Fatal("workboard missing")
	}

	archived, err := Archive(root, tk.ID)
	if err != nil || archived.Status != StatusArchived {
		t.Fatalf("archive: %v status=%s", err, archived.Status)
	}
	if _, err := os.Stat(filepath.Join(Dir(root), tk.ID)); !os.IsNotExist(err) {
		t.Fatal("task dir should be moved to archive")
	}
}

func TestBlockUnblock(t *testing.T) {
	root := t.TempDir()
	tk := newTestTask(t, root, LevelStandard)
	advance(t, root, tk, StatusAnalyzing)
	advance(t, root, tk, StatusPlanned)
	advance(t, root, tk, StatusReady)
	advance(t, root, tk, StatusInProgress)
	if err := Transition(tk, StatusBlocked, "env missing"); err != nil {
		t.Fatal(err)
	}
	if err := Save(root, tk, tk.Rev-1); err != nil {
		t.Fatal(err)
	}
	if tk.Status != StatusBlocked || len(tk.Blockers) == 0 {
		t.Fatalf("block wrong: %+v", tk)
	}
	advance(t, root, tk, StatusInProgress)
	if tk.Status != StatusInProgress {
		t.Fatal("unblock failed")
	}
}
