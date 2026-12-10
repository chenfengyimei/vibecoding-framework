package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func fakeFS() fstest.MapFS {
	return fstest.MapFS{
		"core/PRINCIPLES.md":               {Data: []byte("# Principles\n")},
		"adapters/generic/INSTRUCTIONS.md": {Data: []byte("# Generic\n")},
		"templates/TASK.md":                {Data: []byte("# Task\n")},
		"schemas/task.schema.json":         {Data: []byte(`{"type":"object"}`)},
		"toolchains/generic.json":          {Data: []byte(`{"name":"generic"}`)},
		"config/default.json":              {Data: []byte(`{"schema_version":1}`)},
		"entrypoints/README.md":            {Data: []byte("# .vibecoding\n")},
		"entrypoints/AGENTS.md":            {Data: []byte("<!-- VCF:BEGIN -->\n# VCF\n<!-- VCF:END -->")},
	}
}

func TestMaterializeCreatesLayout(t *testing.T) {
	root := t.TempDir()
	m, err := Materialize(fakeFS(), root, Options{Mode: "a", RulesVersion: "1.0.0-dev"})
	if err != nil {
		t.Fatalf("materialize: %v", err)
	}
	for _, rel := range []string{
		".vibecoding/core/PRINCIPLES.md", ".vibecoding/VERSION", ".vibecoding/.gitignore",
		".vibecoding/MANIFEST.json", ".vibecoding/config/default.json", ".vibecoding/config/project.json",
		".vibecoding/project/README.md", ".vibecoding/state/WORKBOARD.md", ".vibecoding/runtime/README.md",
		".vibecoding/bin/README.md", "AGENTS.md",
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Errorf("missing %s: %v", rel, err)
		}
	}
	if len(m.Files) == 0 {
		t.Fatal("manifest has no files")
	}
	data, _ := os.ReadFile(filepath.Join(root, ".vibecoding", "VERSION"))
	if strings.TrimSpace(string(data)) != "1.0.0-dev" {
		t.Fatalf("VERSION = %q", data)
	}
}

// 源码以 CRLF 检出时，物化产物与 MANIFEST 哈希仍必须是 LF，保证跨平台一致。
func TestMaterializeNormalizesCRLF(t *testing.T) {
	crlf := fstest.MapFS{}
	for name, f := range fakeFS() {
		crlf[name] = &fstest.MapFile{Data: []byte(strings.ReplaceAll(string(f.Data), "\n", "\r\n"))}
	}
	root := t.TempDir()
	m, err := Materialize(crlf, root, Options{Mode: "a", RulesVersion: "1.0.0-dev"})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, ".vibecoding", "core", "PRINCIPLES.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "\r\n") {
		t.Fatal("materialized file kept CRLF")
	}
	for _, e := range m.Files {
		if e.Path != "core/PRINCIPLES.md" {
			continue
		}
		if e.SHA256 != sum([]byte("# Principles\n")) {
			t.Fatalf("MANIFEST hash not LF-normalized: %s", e.SHA256)
		}
	}
}

func TestMaterializeIdempotentAgents(t *testing.T) {
	root := t.TempDir()
	if _, err := Materialize(fakeFS(), root, Options{}); err != nil {
		t.Fatal(err)
	}
	if _, err := Materialize(fakeFS(), root, Options{}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if n := strings.Count(string(data), "VCF:BEGIN"); n != 1 {
		t.Fatalf("VCF:BEGIN count = %d, want 1\n%s", n, data)
	}
}

func TestExistingAgentsPreserved(t *testing.T) {
	root := t.TempDir()
	user := "# My Project Rules\n\nDo not touch foo.\n"
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte(user), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Materialize(fakeFS(), root, Options{}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	text := string(data)
	if !strings.Contains(text, "Do not touch foo.") {
		t.Fatalf("user content lost:\n%s", text)
	}
	if !strings.Contains(text, "VCF:BEGIN") {
		t.Fatal("VCF block missing")
	}
}

func TestProjectDataNotOverwritten(t *testing.T) {
	root := t.TempDir()
	if _, err := Materialize(fakeFS(), root, Options{}); err != nil {
		t.Fatal(err)
	}
	profile := filepath.Join(root, ".vibecoding", "project", "PROJECT_PROFILE.md")
	if err := os.WriteFile(profile, []byte("user knowledge"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(root, ".vibecoding", "config", "project.json")
	if err := os.WriteFile(cfg, []byte(`{"schema_version":1,"mode":"a","custom":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Materialize(fakeFS(), root, Options{}); err != nil {
		t.Fatal(err)
	}
	p, _ := os.ReadFile(profile)
	if string(p) != "user knowledge" {
		t.Fatalf("project knowledge overwritten: %q", p)
	}
	c, _ := os.ReadFile(cfg)
	if !strings.Contains(string(c), "custom") {
		t.Fatalf("project.json overwritten: %q", c)
	}
}

func TestUpsertAgentsReplacesBlock(t *testing.T) {
	root := t.TempDir()
	if err := UpsertAgents(root, "first"); err != nil {
		t.Fatal(err)
	}
	if err := UpsertAgents(root, "second"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	text := string(data)
	if strings.Contains(text, "first") || !strings.Contains(text, "second") {
		t.Fatalf("block not replaced:\n%s", text)
	}
	if strings.Count(text, "VCF:BEGIN") != 1 {
		t.Fatal("duplicate block")
	}
}
