package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var eightElements = []string{"Purpose", "Responsibilities", "Structure", "Entry Points", "Dependencies", "Ownership", "Rules", "Related"}

// SPEC §21 要求框架源码每个主要目录都有八要素 README。此前只靠人工遵守，
// 而 vcf validate docs 只覆盖用户项目的 .vibecoding/，于是框架自己漏了九个目录也没人发现。
// 这里动态遍历而非维护目录清单：新增目录会自动纳入检查。
func TestFrameworkDirectoryNavigation(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}

	// 叶子 Go 包与 workflows 由父目录 README 统一说明；样本项目 stand-in 用户项目，其 README 描述样本本身。
	// rel 已归一为斜杠，这里的键也必须用斜杠字面量，否则 Windows 上 filepath.Join 的反斜杠匹配不上。
	leafParents := map[string]bool{"internal": true, "cmd": true, "resources/adapters": true, ".github": true}
	sampleTrees := []string{"examples", "tests/fixtures"}
	skipNames := map[string]bool{".git": true, "dist": true, "bin": true, "node_modules": true, ".vibecoding": true}

	checked := 0
	err = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if skipNames[filepath.Base(rel)] {
			return filepath.SkipDir
		}
		for _, s := range sampleTrees {
			if strings.HasPrefix(rel, s+"/") {
				return filepath.SkipDir
			}
		}
		if leafParents[filepath.ToSlash(filepath.Dir(rel))] {
			return filepath.SkipDir
		}

		checked++
		data, err := os.ReadFile(filepath.Join(p, "README.md"))
		if err != nil {
			t.Errorf("%s: 缺少 README.md（SPEC §21）", rel)
			return nil
		}
		for _, e := range eightElements {
			if !strings.Contains(string(data), e) {
				t.Errorf("%s/README.md 缺少八要素 %q", rel, e)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked < 25 {
		t.Fatalf("只检查了 %d 个目录，遍历范围可能被误缩小", checked)
	}
}
