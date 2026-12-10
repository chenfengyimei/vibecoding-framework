package main

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chenfengyimei/vibecoding-framework/internal/validation"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
	"github.com/chenfengyimei/vibecoding-framework/resources"
)

// 规则包不含 bin/，解压后模式 B 目录可直接通过导航与配置校验。
func TestPackRulesUsableWithoutCLI(t *testing.T) {
	staging := t.TempDir()
	if _, err := workspace.Materialize(resources.FS, staging, workspace.Options{Mode: "b", RulesVersion: "1.0.0-test"}); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "rules.zip")
	if err := pack(staging, dest); err != nil {
		t.Fatal(err)
	}

	zr, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()

	extracted := t.TempDir()
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
		if strings.HasPrefix(f.Name, ".vibecoding/bin/") {
			t.Fatalf("mode B package must not contain bin/: %s", f.Name)
		}
		target := filepath.Join(extracted, filepath.FromSlash(f.Name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range []string{".vibecoding/core/PRINCIPLES.md", ".vibecoding/core/MODE_B_CHECKLIST.md",
		".vibecoding/MANIFEST.json", ".vibecoding/config/default.json", "AGENTS.vcf-block.md"} {
		var found bool
		for _, n := range names {
			if n == want {
				found = true
			}
		}
		if !found {
			t.Errorf("missing %s in rules package", want)
		}
	}

	if r := validation.Docs(extracted); !r.OK {
		t.Fatalf("extracted mode B layout fails docs validation: %+v", r.Checks)
	}
	if r := validation.Config(extracted); !r.OK {
		t.Fatalf("extracted mode B layout fails config validation: %+v", r.Checks)
	}
	block, err := os.ReadFile(filepath.Join(extracted, "AGENTS.vcf-block.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(block), "VCF:BEGIN") {
		t.Fatal("AGENTS block template missing marker")
	}
}
