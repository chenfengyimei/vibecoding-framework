package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultSafetyFloor(t *testing.T) {
	cfg := Default()
	if err := Validate(cfg); err != nil {
		t.Fatalf("default config invalid: %v", err)
	}
	if cfg.Git.AllowForcePush || cfg.Git.AllowResetHard || cfg.Git.DeleteMergedBranches {
		t.Fatal("git safety floor must be false by default")
	}
	if cfg.Security.AllowProductionCommands || cfg.Security.AllowExternalPublish {
		t.Fatal("security safety floor must be false by default")
	}
}

func TestClampSafetyFloor(t *testing.T) {
	cfg := Default()
	cfg.Git.AllowForcePush = true
	cfg.Security.AllowExternalPublish = true
	warnings := ClampSafetyFloor(&cfg)
	if cfg.Git.AllowForcePush || cfg.Security.AllowExternalPublish {
		t.Fatal("safety floor not clamped")
	}
	if len(warnings) != 2 {
		t.Fatalf("warnings = %v, want 2 entries", warnings)
	}
}

func TestLoadMergeAndClamp(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".vibecoding", "config")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// project.json 试图放宽安全底线并修改合法项。
	project := `{"schema_version":1,"git":{"allow_force_push":true,"branch_prefix":"task"},"tasks":{"lease_minutes":30}}`
	if err := os.WriteFile(filepath.Join(dir, "project.json"), []byte(project), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, warnings, err := Load(root)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Git.BranchPrefix != "task" || cfg.Tasks.LeaseMinutes != 30 {
		t.Fatalf("merge failed: %+v", cfg)
	}
	if cfg.Git.AllowForcePush {
		t.Fatal("project.json must not loosen safety floor")
	}
	if len(warnings) == 0 {
		t.Fatal("expected clamp warning")
	}
	if err := Validate(cfg); err != nil {
		t.Fatalf("validate: %v", err)
	}
}

func TestLoadRejectsNewerSchema(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".vibecoding", "config")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "project.json"), []byte(`{"schema_version":99}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Load(root); err == nil {
		t.Fatal("expected error for newer schema_version")
	}
}

func TestGetSetKey(t *testing.T) {
	cfg := Default()
	v, err := GetKey(cfg, "tasks.lease_minutes")
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := v.(float64); !ok || n != 120 {
		t.Fatalf("get = %v (%T)", v, v)
	}
	out, err := SetKey(cfg, "tasks.lease_minutes", "45")
	if err != nil {
		t.Fatal(err)
	}
	if out.Tasks.LeaseMinutes != 45 {
		t.Fatalf("set failed: %d", out.Tasks.LeaseMinutes)
	}
	if _, err := SetKey(cfg, "git.allow_force_push", "true"); err != nil {
		t.Fatal(err)
	}
	out2, _ := SetKey(cfg, "git.allow_force_push", "true")
	if out2.Git.AllowForcePush {
		t.Fatal("SetKey must clamp safety floor")
	}
}
