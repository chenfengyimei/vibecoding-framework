package acceptance

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/chenfengyimei/vibecoding-framework/internal/bootstrap"
	"github.com/chenfengyimei/vibecoding-framework/resources"
)

func initProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if _, err := bootstrap.Init(resources.FS, root, bootstrap.InitOptions{GitInit: true}); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestAllSuitesPassOnFreshProject(t *testing.T) {
	root := initProject(t)
	for _, s := range Suites {
		rep, err := Run(root, s, false)
		if err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		if !rep.OK {
			for _, c := range rep.Cases {
				if !c.OK && !c.Manual {
					t.Errorf("%s %s failed: %s", s, c.ID, c.Message)
				}
			}
		}
	}
}

func TestUnknownSuite(t *testing.T) {
	if _, err := Run(t.TempDir(), "nope", false); err == nil {
		t.Fatal("unknown suite must error")
	}
}

func TestBehaviorIsManualAndExcludedFromOK(t *testing.T) {
	rep, err := Run(initProject(t), "behavior", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Cases) != 6 || rep.ManualPending != 6 {
		t.Fatalf("expected 6 manual cases, got %+v", rep)
	}
	if !rep.OK {
		t.Fatal("manual cases must not fail the automated report")
	}
	for _, c := range rep.Cases {
		if !c.Manual {
			t.Fatalf("%s not marked manual", c.ID)
		}
	}
}

func TestUpgradeSuiteDetectsTamperedFrameworkFile(t *testing.T) {
	root := initProject(t)
	p := filepath.Join(root, ".vibecoding", "core", "PRINCIPLES.md")
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, append(data, []byte("\ntampered\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := Run(root, "upgrade", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.OK {
		t.Fatal("SHA-256 drift not detected")
	}
}

func TestRecordWritesEvidence(t *testing.T) {
	root := initProject(t)
	rep, err := Run(root, "smoke", true)
	if err != nil {
		t.Fatal(err)
	}
	if rep.EvidenceDir == "" {
		t.Fatal("evidence dir not reported")
	}
	for _, name := range []string{"ACCEPTANCE.json", "ACCEPTANCE.md"} {
		if _, err := os.Stat(filepath.Join(rep.EvidenceDir, name)); err != nil {
			t.Fatalf("missing evidence %s: %v", name, err)
		}
	}
}
