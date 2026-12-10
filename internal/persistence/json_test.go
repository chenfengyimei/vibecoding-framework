package persistence

import (
	"path/filepath"
	"testing"
)

func TestWriteReadRoundtrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.json")
	in := map[string]any{"schema_version": float64(1), "name": "vcf"}
	if err := WriteJSON(path, in, 0o644); err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := ReadJSON(path, &out); err != nil {
		t.Fatal(err)
	}
	if out["name"] != "vcf" {
		t.Fatalf("roundtrip mismatch: %v", out)
	}
}

func TestCheckSchemaVersion(t *testing.T) {
	if err := CheckSchemaVersion([]byte(`{"schema_version":1}`), 1); err != nil {
		t.Fatalf("v1 should pass: %v", err)
	}
	if err := CheckSchemaVersion([]byte(`{"schema_version":2}`), 1); err == nil {
		t.Fatal("v2 should be rejected when max=1")
	}
	if err := CheckSchemaVersion([]byte(`{}`), 1); err != nil {
		t.Fatalf("absent schema_version should pass: %v", err)
	}
}
