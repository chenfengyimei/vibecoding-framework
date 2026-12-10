package collaboration

import (
	"testing"

	"github.com/chenfengyimei/vibecoding-framework/internal/task"
)

func mk(t *testing.T, root, title string, owned []string) *task.Task {
	t.Helper()
	tk, err := task.New(root, title, task.LevelStandard, "medium", "agent", "win")
	if err != nil {
		t.Fatal(err)
	}
	tk.OwnedPaths = owned
	tk.Rev++
	if err := task.Save(root, tk, tk.Rev-1); err != nil {
		t.Fatal(err)
	}
	return tk
}

func setStatus(t *testing.T, root, id, status string) {
	t.Helper()
	tk, err := task.Load(root, id)
	if err != nil {
		t.Fatal(err)
	}
	tk.Status = status
	tk.Rev++
	if err := task.Save(root, tk, tk.Rev-1); err != nil {
		t.Fatal(err)
	}
}

// M01：两个独立模块并行，路径不相交。
func TestM01Disjoint(t *testing.T) {
	root := t.TempDir()
	a := mk(t, root, "a", []string{"src/a/"})
	b := mk(t, root, "b", []string{"src/b/"})
	d, err := CheckDisjoint(root, a.ID, b.ID)
	if err != nil || !d.Disjoint {
		t.Fatalf("M01 expected disjoint: %+v %v", d, err)
	}
}

// M02：两个任务修改同一文件，检测冲突。
func TestM02SameFileConflict(t *testing.T) {
	root := t.TempDir()
	a := mk(t, root, "a", []string{"src/shared.go"})
	b := mk(t, root, "b", []string{"src/shared.go"})
	d, _ := CheckDisjoint(root, a.ID, b.ID)
	if d.Disjoint || len(d.Overlap) == 0 {
		t.Fatal("M02 conflict not detected")
	}
	conflicts, _ := SameFileConflicts(root, []string{a.ID, b.ID})
	if len(conflicts["src/shared.go"]) != 2 {
		t.Fatal("M02 same-file owners wrong")
	}
}

// M03：Agent 中断后由新 Agent 接管。
func TestM03Takeover(t *testing.T) {
	root := t.TempDir()
	a := mk(t, root, "a", nil)
	if _, err := Claim(root, a.ID, "A", 60); err != nil {
		t.Fatal(err)
	}
	if _, err := Release(root, a.ID, "A"); err != nil {
		t.Fatal(err)
	}
	if _, err := Claim(root, a.ID, "B", 60); err != nil {
		t.Fatalf("M03 takeover failed: %v", err)
	}
}

// M04/M05：Reviewer 状态与 Integrator 门禁。
func TestM04M05Integrator(t *testing.T) {
	root := t.TempDir()
	a := mk(t, root, "a", nil)
	setStatus(t, root, a.ID, task.StatusReview)
	rep, err := IntegratorCheck(root, a.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Reviewed {
		t.Fatal("M04 reviewed flag wrong")
	}
	if !rep.Allowed {
		t.Fatalf("M05 integrator should allow: %+v", rep)
	}
}

// M06：依赖未完成时禁止集成。
func TestM06Dependencies(t *testing.T) {
	root := t.TempDir()
	dep := mk(t, root, "dep", nil)
	a := mk(t, root, "a", nil)
	tk, _ := task.Load(root, a.ID)
	tk.Dependencies = []string{dep.ID}
	tk.Status = task.StatusReview
	tk.Rev++
	task.Save(root, tk, tk.Rev-1)

	rep, _ := IntegratorCheck(root, a.ID, "")
	if rep.DependenciesDone {
		t.Fatal("M06 unfinished dependency should block")
	}
	setStatus(t, root, dep.ID, task.StatusDone)
	rep, _ = IntegratorCheck(root, a.ID, "")
	if !rep.DependenciesDone {
		t.Fatal("M06 finished dependency should pass")
	}
}

// M07：同一任务重复认领检测锁冲突。
func TestM07DuplicateClaim(t *testing.T) {
	root := t.TempDir()
	a := mk(t, root, "a", nil)
	if _, err := Claim(root, a.ID, "A", 60); err != nil {
		t.Fatal(err)
	}
	if _, err := Claim(root, a.ID, "B", 60); err == nil {
		t.Fatal("M07 duplicate claim should be blocked")
	}
}
