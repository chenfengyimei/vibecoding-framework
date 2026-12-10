package update

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSumFor(t *testing.T) {
	sums := "abc123  vcf-linux-amd64\ndef456  vcf-rules-v1.0.0.zip\n"
	got, err := sumFor(sums, "vcf-rules-v1.0.0.zip")
	if err != nil || got != "def456" {
		t.Fatalf("sumFor = %q, %v", got, err)
	}
	if _, err := sumFor(sums, "missing.zip"); err == nil {
		t.Fatal("missing entry must error")
	}
	// sha256sum 二进制模式会带 * 前缀。
	if got, err := sumFor("aa  *x.zip\n", "x.zip"); err != nil || got != "aa" {
		t.Fatalf("binary-mode entry: %q %v", got, err)
	}
}

func TestFetchReleaseRejectsBadInput(t *testing.T) {
	for _, repo := range []string{"", "owner", "a/b/c", "owner/name;rm", "https://evil/x"} {
		if _, _, err := FetchRelease(repo, "v1.0.0", 0); err == nil {
			t.Errorf("repo %q must be rejected", repo)
		}
	}
	for _, tag := range []string{"", "v1.0.0/../x", "a b", "v1;rm"} {
		if _, _, err := FetchRelease(DefaultRepo, tag, 0); err == nil {
			t.Errorf("tag %q must be rejected", tag)
		}
	}
}

func writeZip(t *testing.T, path string, entries map[string]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for name, body := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestUnzipRejectsTraversal(t *testing.T) {
	for _, name := range []string{"../escape.txt", "a/../../escape.txt", "/abs.txt"} {
		src := filepath.Join(t.TempDir(), "bad.zip")
		writeZip(t, src, map[string]string{name: "x"})
		dest := t.TempDir()
		err := unzip(src, dest)
		if err == nil || !strings.Contains(err.Error(), "unsafe path") {
			t.Fatalf("entry %q must be rejected, got %v", name, err)
		}
	}
}

func TestUnzipExtracts(t *testing.T) {
	src := filepath.Join(t.TempDir(), "ok.zip")
	writeZip(t, src, map[string]string{
		".vibecoding/MANIFEST.json":      `{"schema_version":1}`,
		".vibecoding/core/PRINCIPLES.md": "# P\n",
		"AGENTS.vcf-block.md":            "<!-- VCF:BEGIN -->",
	})
	dest := t.TempDir()
	if err := unzip(src, dest); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{".vibecoding/MANIFEST.json", ".vibecoding/core/PRINCIPLES.md", "AGENTS.vcf-block.md"} {
		if _, err := os.Stat(filepath.Join(dest, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing %s: %v", rel, err)
		}
	}
}
