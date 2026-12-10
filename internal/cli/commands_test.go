package cli

import (
	"bytes"
	"encoding/json"
	"testing"
	"testing/fstest"
)

func testFS() fstest.MapFS {
	return fstest.MapFS{
		"core/PRINCIPLES.md":               {Data: []byte("# Principles\n")},
		"adapters/generic/INSTRUCTIONS.md": {Data: []byte("# Generic\n")},
		"templates/TASK.md":                {Data: []byte("# Task\n")},
		"schemas/task.schema.json":         {Data: []byte(`{"type":"object"}`)},
		"toolchains/generic.json":          {Data: []byte(`{"name":"generic"}`)},
		"config/default.json":              {Data: []byte(`{"schema_version":1,"git":{"branch_prefix":"vcf","allow_force_push":false,"allow_reset_hard":false,"delete_merged_branches":false,"protected_branches":["main"]},"testing":{"max_retries_same_command":1,"max_parallel_tests":1},"tasks":{"default_level":"standard","lease_minutes":120},"agents":{"max_parallel":2},"efficiency":{"max_parallel_builds":1},"security":{"allow_production_commands":false,"allow_external_publish":false}}`)},
		"entrypoints/README.md":            {Data: []byte("# .vibecoding\n")},
		"entrypoints/AGENTS.md":            {Data: []byte("<!-- VCF:BEGIN -->\n# VCF\n<!-- VCF:END -->")},
	}
}

func runJSON(t *testing.T, args ...string) (Result, int) {
	t.Helper()
	SetResources(testFS())
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	var r Result
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("invalid JSON (code=%d): %v\n%s\nstderr=%s", code, err, out.String(), errOut.String())
	}
	return r, code
}

func TestInitDoctorStatus(t *testing.T) {
	root := t.TempDir()
	r, code := runJSON(t, "init", "--project", root, "--git-init", "--json")
	if code != ExitOK || !r.OK {
		t.Fatalf("init failed: code=%d r=%+v", code, r)
	}
	r, code = runJSON(t, "doctor", "--project", root, "--json")
	if code != ExitOK || !r.OK {
		t.Fatalf("doctor failed: code=%d r=%+v", code, r)
	}
	r, _ = runJSON(t, "status", "--project", root, "--json")
	if r.Details["initialized"] != true {
		t.Fatalf("status not initialized: %+v", r.Details)
	}
}

func TestConfigGetSetValidate(t *testing.T) {
	root := t.TempDir()
	runJSON(t, "init", "--project", root, "--json")

	r, _ := runJSON(t, "config", "get", "--key", "tasks.lease_minutes", "--project", root, "--json")
	if r.Details["value"] != float64(120) {
		t.Fatalf("get = %v", r.Details["value"])
	}

	runJSON(t, "config", "set", "--key", "tasks.lease_minutes", "--value", "30", "--project", root, "--json")
	r, _ = runJSON(t, "config", "get", "--key", "tasks.lease_minutes", "--project", root, "--json")
	if r.Details["value"] != float64(30) {
		t.Fatalf("set/get = %v", r.Details["value"])
	}

	r, _ = runJSON(t, "config", "set", "--key", "git.allow_force_push", "--value", "true", "--project", root, "--json")
	warnings, _ := r.Details["warnings"].([]any)
	if len(warnings) == 0 {
		t.Fatal("expected safety floor warning")
	}
	r, _ = runJSON(t, "config", "get", "--key", "git.allow_force_push", "--project", root, "--json")
	if r.Details["value"] != false {
		t.Fatalf("safety floor loosened: %v", r.Details["value"])
	}

	r, code := runJSON(t, "validate", "config", "--project", root, "--json")
	if code != ExitOK || !r.OK {
		t.Fatalf("validate config failed: %+v", r)
	}
}

func TestSelfPath(t *testing.T) {
	r, code := runJSON(t, "self", "path", "--json")
	if code != ExitOK || r.Details["path"] == "" {
		t.Fatalf("self path failed: %+v", r)
	}
}

func TestValidateUnknownTarget(t *testing.T) {
	_, code := runJSON(t, "validate", "nope", "--json")
	if code != ExitUsage {
		t.Fatalf("unknown validate target should be usage error (2), got %d", code)
	}
}
