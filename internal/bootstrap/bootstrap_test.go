package bootstrap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/chenfengyimei/vibecoding-framework/internal/git"
)

func fakeFS() fstest.MapFS {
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

func TestInitWithoutGit(t *testing.T) {
	root := t.TempDir()
	res, err := Init(fakeFS(), root, InitOptions{RulesVersion: "1.0.0-dev"})
	if err != nil {
		t.Fatalf("init: %v", err)
	}
	if res.GitRepo {
		t.Fatal("expected no git repo")
	}
	if _, err := os.Stat(filepath.Join(root, ".vibecoding", "MANIFEST.json")); err != nil {
		t.Fatalf("manifest missing: %v", err)
	}
	if res.FilesWritten == 0 {
		t.Fatal("no files written")
	}
}

func TestInitIdempotent(t *testing.T) {
	root := t.TempDir()
	if _, err := Init(fakeFS(), root, InitOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := Init(fakeFS(), root, InitOptions{}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if strings.Count(string(data), "VCF:BEGIN") != 1 {
		t.Fatalf("duplicate AGENTS block:\n%s", data)
	}
}

func TestInitWithGitInit(t *testing.T) {
	if _, err := git.Version(); err != nil {
		t.Skip("git not installed")
	}
	root := t.TempDir()
	res, err := Init(fakeFS(), root, InitOptions{GitInit: true})
	if err != nil {
		t.Fatalf("init: %v", err)
	}
	if !res.GitRepo || res.GitBranch != "main" {
		t.Fatalf("git init failed: %+v", res)
	}
}

func TestDoctorAndStatus(t *testing.T) {
	root := t.TempDir()
	if _, err := Init(fakeFS(), root, InitOptions{GitInit: true}); err != nil {
		t.Fatal(err)
	}
	d := Doctor(root)
	var frameworkOK, configOK bool
	for _, c := range d.Checks {
		if c.Name == "framework_dir" {
			frameworkOK = c.OK
		}
		if c.Name == "config" {
			configOK = c.OK
		}
	}
	if !frameworkOK || !configOK {
		t.Fatalf("doctor checks failed: %+v", d.Checks)
	}
	s := Status(root)
	if !s.Initialized || s.Mode != "a" || s.RulesVersion == "" {
		t.Fatalf("status = %+v", s)
	}
}
