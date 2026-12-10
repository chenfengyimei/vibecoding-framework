package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAtomicWriteAndRead(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "file.json")
	if err := AtomicWrite(path, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	data, ok, err := ReadFileIfExists(path)
	if err != nil || !ok || string(data) != "hello" {
		t.Fatalf("read = %q ok=%v err=%v", data, ok, err)
	}
	if err := AtomicWrite(path, []byte("world"), 0o644); err != nil {
		t.Fatalf("overwrite: %v", err)
	}
	data, _, _ = ReadFileIfExists(path)
	if string(data) != "world" {
		t.Fatalf("overwrite failed: %q", data)
	}
	// 无残留临时文件。
	entries, _ := os.ReadDir(filepath.Dir(path))
	for _, e := range entries {
		if filepath.Base(e.Name()) != "file.json" {
			t.Fatalf("unexpected leftover: %s", e.Name())
		}
	}
}

func TestReadFileIfExistsMissing(t *testing.T) {
	data, ok, err := ReadFileIfExists(filepath.Join(t.TempDir(), "nope"))
	if err != nil || ok || data != nil {
		t.Fatalf("missing file: data=%v ok=%v err=%v", data, ok, err)
	}
}
