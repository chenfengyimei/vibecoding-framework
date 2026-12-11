package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chenfengyimei/vibecoding-framework/internal/persistence"
	"github.com/chenfengyimei/vibecoding-framework/internal/platform"
	"github.com/chenfengyimei/vibecoding-framework/internal/security"
)

// SetProjectOverride 将单个键值写入 config/project.json（仅覆盖项），保留其余内容。
// 安全底线键被强制为 false 并返回警告。
func SetProjectOverride(projectRoot, key, value string) ([]string, error) {
	path := filepath.Join(projectRoot, ".vibecoding", "config", "project.json")
	m := map[string]any{}
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, &m); err != nil {
			return nil, fmt.Errorf("parse project.json: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	m["schema_version"] = float64(persistence.CurrentSchemaVersion)

	parts := strings.Split(key, ".")
	cur := m
	for i, p := range parts {
		if i == len(parts)-1 {
			cur[p] = parseScalar(value)
			break
		}
		next, ok := cur[p].(map[string]any)
		if !ok {
			next = map[string]any{}
			cur[p] = next
		}
		cur = next
	}

	var warnings []string
	for _, floor := range security.SafetyFloorKeys {
		fp := strings.Split(floor, ".")
		if len(fp) != 2 {
			continue
		}
		if sub, ok := m[fp[0]].(map[string]any); ok {
			if b, ok := sub[fp[1]].(bool); ok && b {
				sub[fp[1]] = false
				warnings = append(warnings, floor)
			}
		}
	}
	for _, floor := range security.SafetyFloorTrueKeys {
		fp := strings.Split(floor, ".")
		if len(fp) != 2 {
			continue
		}
		if sub, ok := m[fp[0]].(map[string]any); ok {
			if b, ok := sub[fp[1]].(bool); ok && !b {
				sub[fp[1]] = true
				warnings = append(warnings, floor)
			}
		}
	}

	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	data = append(data, '\n')
	return warnings, platform.AtomicWrite(path, data, 0o644)
}
