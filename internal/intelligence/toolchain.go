// Package intelligence 实现 S01 项目理解：技术栈识别、扫描、PROJECT_INDEX 与地图。
package intelligence

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// Toolchain 镜像 resources/toolchains/*.json。
type Toolchain struct {
	Name   string `json:"name"`
	Detect struct {
		Markers []string `json:"markers"`
		Globs   []string `json:"globs"`
		// MinMatches 是仅靠 glob 命中所需的最少文件数（默认 1）。
		// monorepo 需 ≥2 个清单，否则单模块项目会被误判。
		MinMatches int `json:"min_matches"`
	} `json:"detect"`
	Dirs struct {
		Source []string `json:"source"`
		Test   []string `json:"test"`
		Build  []string `json:"build"`
	} `json:"dirs"`
	DependencyManagers []string `json:"dependency_managers"`
	BuildCommands      []string `json:"build_commands"`
	Test               struct {
		Frameworks []string `json:"frameworks"`
		Commands   struct {
			Unit        []string `json:"unit"`
			Integration []string `json:"integration"`
			E2E         []string `json:"e2e"`
		} `json:"commands"`
		Dirs  []string `json:"dirs"`
		Globs []string `json:"globs"`
	} `json:"test"`
	StaticAnalysis []string `json:"static_analysis"`
	Exclude        []string `json:"exclude"`
	ImpactHints    []string `json:"impact_hints"`
}

// LoadToolchains 从嵌入资源读取全部技术栈描述。
func LoadToolchains(fsys fs.FS) ([]Toolchain, error) {
	entries, err := fs.ReadDir(fsys, "toolchains")
	if err != nil {
		return nil, err
	}
	var tcs []Toolchain
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := fs.ReadFile(fsys, path.Join("toolchains", e.Name()))
		if err != nil {
			return nil, err
		}
		var tc Toolchain
		if err := json.Unmarshal(data, &tc); err != nil {
			return nil, fmt.Errorf("parse toolchain %s: %w", e.Name(), err)
		}
		tcs = append(tcs, tc)
	}
	return tcs, nil
}

// Stack 是识别出的技术栈。
type Stack struct {
	Language   string   `json:"language"`
	Confidence string   `json:"confidence"`
	Evidence   []string `json:"evidence"`
}

// DetectStacks 基于文件列表识别技术栈。marker 命中为 high，仅 glob 命中为 medium，无命中回退 generic。
func DetectStacks(files []string, tcs []Toolchain) []Stack {
	bases := map[string]bool{}
	for _, f := range files {
		bases[path.Base(f)] = true
	}
	var stacks []Stack
	for _, tc := range tcs {
		if tc.Name == "generic" {
			continue
		}
		var evidence []string
		markerHit := false
		for _, m := range tc.Detect.Markers {
			if bases[m] {
				evidence = append(evidence, m)
				markerHit = true
			}
		}
		globHit := false
		matched := map[string]bool{}
		for _, g := range tc.Detect.Globs {
			for _, f := range globMatches(files, g) {
				matched[f] = true
			}
		}
		need := tc.Detect.MinMatches
		if need < 1 {
			need = 1
		}
		if len(matched) >= need {
			globHit = true
			for _, g := range tc.Detect.Globs {
				if matchGlob(files, g) {
					evidence = append(evidence, g)
					break
				}
			}
		}
		if markerHit || globHit {
			conf := "medium"
			if markerHit {
				conf = "high"
			}
			stacks = append(stacks, Stack{Language: tc.Name, Confidence: conf, Evidence: evidence})
		}
	}
	if len(stacks) == 0 {
		stacks = append(stacks, Stack{Language: "generic", Confidence: "low", Evidence: []string{"no marker matched"}})
	}
	return stacks
}

// globMatches 返回命中 glob 的文件（支持 **/*.ext 与 *.ext 形式的简单后缀匹配）。
func globMatches(files []string, glob string) []string {
	g := strings.TrimPrefix(glob, "**/")
	var hits []string
	if strings.HasPrefix(g, "*.") {
		ext := g[1:]
		for _, f := range files {
			if strings.HasSuffix(f, ext) {
				hits = append(hits, f)
			}
		}
		return hits
	}
	for _, f := range files {
		if ok, _ := path.Match(g, path.Base(f)); ok {
			hits = append(hits, f)
		}
	}
	return hits
}

// matchGlob 判断 glob 是否命中任一文件。
func matchGlob(files []string, glob string) bool {
	return len(globMatches(files, glob)) > 0
}

// ToolchainByName 返回指定名称的描述。
func ToolchainByName(tcs []Toolchain, name string) (Toolchain, bool) {
	for _, tc := range tcs {
		if tc.Name == name {
			return tc, true
		}
	}
	return Toolchain{}, false
}
