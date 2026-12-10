package testing

import (
	"os"
	"path/filepath"
	tt "testing"

	"github.com/chenfengyimei/vibecoding-framework/internal/intelligence"
)

func TestDecideLevel(t *tt.T) {
	cases := []struct {
		name    string
		changed []string
		flags   Flags
		want    string
	}{
		{"T01 comment/docs", []string{"README.md"}, Flags{}, L0},
		{"T02 markdown", []string{"docs/a.md", "b.txt"}, Flags{}, L0},
		{"T03 variable", []string{"a.go"}, Flags{}, L1},
		{"T04 bug", []string{"a.go"}, Flags{}, L1},
		{"T05 module", []string{"a.go", "b.go", "c.go", "d.go"}, Flags{}, L2},
		{"T06 public", []string{"a.go"}, Flags{PublicInterface: true}, L3},
		{"T07 database", []string{"a.go"}, Flags{Database: true}, L3},
		{"T08 final", []string{"a.go"}, Flags{FinalAcceptance: true}, L4},
		{"docs-only flag", []string{"a.go"}, Flags{DocsOnly: true}, L0},
	}
	for _, c := range cases {
		if got := DecideLevel(c.changed, c.flags); got != c.want {
			t.Errorf("%s: got %s want %s", c.name, got, c.want)
		}
	}
}

func TestPlanCommands(t *tt.T) {
	tcs := []intelligence.Toolchain{{
		Name: "python",
		Test: struct {
			Frameworks []string `json:"frameworks"`
			Commands   struct {
				Unit        []string `json:"unit"`
				Integration []string `json:"integration"`
				E2E         []string `json:"e2e"`
			} `json:"commands"`
			Dirs  []string `json:"dirs"`
			Globs []string `json:"globs"`
		}{},
	}}
	tcs[0].Test.Commands.Unit = []string{"pytest -q"}
	tcs[0].Test.Commands.Integration = []string{"pytest -m integration"}
	tcs[0].Test.Commands.E2E = []string{"behave"}
	stacks := []intelligence.Stack{{Language: "python"}}

	if cmds := PlanCommands(L0, stacks, tcs); len(cmds) != 0 {
		t.Errorf("L0 should run nothing: %v", cmds)
	}
	if cmds := PlanCommands(L1, stacks, tcs); len(cmds) != 1 || cmds[0] != "pytest -q" {
		t.Errorf("L1 unit only: %v", cmds)
	}
	if cmds := PlanCommands(L3, stacks, tcs); len(cmds) != 2 {
		t.Errorf("L3 unit+integration: %v", cmds)
	}
	if cmds := PlanCommands(L4, stacks, tcs); len(cmds) != 3 {
		t.Errorf("L4 all: %v", cmds)
	}
}

func TestCacheKeyStability(t *tt.T) {
	in := CacheInput{Command: "pytest", Scope: "x", SourceFingerprint: "abc", Runtime: "go1", OSArch: "linux/amd64"}
	k1 := CacheKey(in)
	k2 := CacheKey(in)
	if k1 != k2 {
		t.Fatal("cache key not stable")
	}
	in.Command = "other"
	if CacheKey(in) == k1 {
		t.Fatal("different command should change key")
	}
}

func runEcho(t *tt.T, root, cmd string, src []string) *Evidence {
	t.Helper()
	ev, err := Run(root, "", cmd, "scope", L1, src, nil, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	return ev
}

func TestT09T10T12CacheReuseAndInvalidate(t *tt.T) {
	root := t.TempDir()
	src := filepath.Join(root, "a.txt")
	os.WriteFile(src, []byte("v1"), 0o644)

	ev1 := runEcho(t, root, "echo ok", []string{"a.txt"})
	if ev1.ExitCode != 0 || ev1.ReusedFrom != "" {
		t.Fatalf("first run: %+v", ev1)
	}
	ev2 := runEcho(t, root, "echo ok", []string{"a.txt"})
	if ev2.ReusedFrom == "" {
		t.Fatal("T09/T12 second run should reuse")
	}
	os.WriteFile(src, []byte("v2"), 0o644)
	ev3 := runEcho(t, root, "echo ok", []string{"a.txt"})
	if ev3.ReusedFrom != "" {
		t.Fatal("T10 source change should invalidate cache")
	}
}

func TestT11FailureNotReused(t *tt.T) {
	root := t.TempDir()
	ev := runEcho(t, root, "exit 1", nil)
	if ev.ExitCode == 0 {
		t.Fatal("expected failure exit code")
	}
	if _, ok := LookupCache(root, ev.CacheKey); ok {
		t.Fatal("failed result must not be reusable")
	}
	ev2 := runEcho(t, root, "exit 1", nil)
	if ev2.ReusedFrom != "" {
		t.Fatal("T11 failure should not reuse")
	}
}
