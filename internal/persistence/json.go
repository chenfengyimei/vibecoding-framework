// Package persistence 提供统一 JSON 持久化原语与 schema 版本校验。
package persistence

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/chenfengyimei/vibecoding-framework/internal/platform"
)

// CurrentSchemaVersion 是当前写入的状态 schema 版本。
const CurrentSchemaVersion = 1

// ReadJSON 读取并反序列化 JSON 文件。
func ReadJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// WriteJSON 以原子写序列化并保存 JSON（缩进两空格）。
func WriteJSON(path string, v any, perm os.FileMode) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return platform.AtomicWrite(path, data, perm)
}

// CheckSchemaVersion 校验原始 JSON 的 schema_version 不高于 max。
// 高于 max 时拒绝（调用方应返回错误码 2），避免旧写者破坏新数据。
func CheckSchemaVersion(data []byte, max int) error {
	var probe struct {
		SchemaVersion int `json:"schema_version"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	if probe.SchemaVersion > max {
		return fmt.Errorf("schema_version %d is newer than supported %d", probe.SchemaVersion, max)
	}
	return nil
}
