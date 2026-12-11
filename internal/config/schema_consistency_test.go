package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// schema 与 Go 校验必须是同一份契约。此前 worktree_policy 的枚举、max_parallel 与
// max_retries_same_command 的上界在两边不一致——Schema 声明的取值被 Go 拒绝，
// 或 Go 放行 Schema 禁止的取值。本测试直接读 Schema 约束逐值核对，杜绝再次漂移。

type schemaProp struct {
	Type    string   `json:"type"`
	Enum    []any    `json:"enum"`
	Minimum *float64 `json:"minimum"`
	Maximum *float64 `json:"maximum"`
}

func loadSchemaProps(t *testing.T) map[string]schemaProp {
	t.Helper()
	path := filepath.Join("..", "..", "resources", "schemas", "config.schema.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Properties map[string]struct {
			Properties map[string]schemaProp `json:"properties"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	out := map[string]schemaProp{}
	for domain, d := range doc.Properties {
		for name, p := range d.Properties {
			out[domain+"."+name] = p
		}
	}
	if len(out) == 0 {
		t.Fatal("schema 未解析出任何属性")
	}
	return out
}

func validates(key, value string) bool {
	cfg, err := SetKey(Default(), key, value)
	if err != nil {
		return false
	}
	return Validate(cfg) == nil
}

func TestSchemaEnumsMatchGoValidation(t *testing.T) {
	for key, p := range loadSchemaProps(t) {
		if len(p.Enum) == 0 {
			continue
		}
		for _, v := range p.Enum {
			s := fmt.Sprint(v)
			if !validates(key, s) {
				t.Errorf("%s: Schema 允许的取值 %q 被 Go 校验拒绝", key, s)
			}
		}
		if validates(key, "vcf-bogus-value") {
			t.Errorf("%s: Go 校验放行了 Schema 枚举外的取值", key)
		}
	}
}

func TestSchemaNumericBoundsMatchGoValidation(t *testing.T) {
	for key, p := range loadSchemaProps(t) {
		if p.Type != "integer" {
			continue
		}
		if p.Minimum != nil {
			min := int(*p.Minimum)
			if !validates(key, fmt.Sprint(min)) {
				t.Errorf("%s: Schema 下界 %d 被 Go 拒绝", key, min)
			}
			if validates(key, fmt.Sprint(min-1)) {
				t.Errorf("%s: Go 放行了低于 Schema 下界 %d 的取值", key, min)
			}
		}
		if p.Maximum != nil {
			max := int(*p.Maximum)
			if !validates(key, fmt.Sprint(max)) {
				t.Errorf("%s: Schema 上界 %d 被 Go 拒绝", key, max)
			}
			if validates(key, fmt.Sprint(max+1)) {
				t.Errorf("%s: Go 放行了超过 Schema 上界 %d 的取值", key, max)
			}
		}
	}
}

// 反向底线在 Schema 里是 const true，Go 侧必须钳回而不是接受。
func TestSchemaConstTrueIsClampedNotAccepted(t *testing.T) {
	cfg, warnings, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_ = cfg
	if len(warnings) != 0 {
		t.Fatalf("默认配置不应触发收紧告警: %v", warnings)
	}
	clamped := Default()
	clamped.Agents.RequireDisjointPaths = false
	got := ClampSafetyFloor(&clamped)
	if !clamped.Agents.RequireDisjointPaths || len(got) == 0 {
		t.Fatalf("反向底线未被钳回: %v", got)
	}
}
