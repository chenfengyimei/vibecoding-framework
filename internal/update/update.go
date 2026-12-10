// Package update 实现框架升级与回滚，只处理 framework-owned 文件。
package update

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/persistence"
	"github.com/chenfengyimei/vibecoding-framework/internal/platform"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

// Report 是升级/检查报告。
type Report struct {
	BackupID  string   `json:"backup_id,omitempty"`
	Added     []string `json:"added"`
	Updated   []string `json:"updated"`
	Kept      []string `json:"kept"`
	Conflicts []string `json:"conflicts"`
	Removed   []string `json:"removed"`
}

func fileSHA(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// LoadManifest 读取当前 MANIFEST。
func LoadManifest(root string) (*workspace.Manifest, error) {
	var m workspace.Manifest
	if err := persistence.ReadJSON(filepath.Join(workspace.Root(root), "MANIFEST.json"), &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func loadSourceManifest(source string) (*workspace.Manifest, error) {
	var m workspace.Manifest
	if err := persistence.ReadJSON(filepath.Join(source, "MANIFEST.json"), &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func baselineSHA(m *workspace.Manifest, rel string) string {
	for _, f := range m.Files {
		if f.Path == rel {
			return f.SHA256
		}
	}
	return ""
}

// Check 对比当前与来源，生成变更分类（不写入）。
func Check(root, source string) (*Report, error) {
	cur, err := LoadManifest(root)
	if err != nil {
		return nil, err
	}
	src, err := loadSourceManifest(source)
	if err != nil {
		return nil, err
	}
	rep := &Report{Added: []string{}, Updated: []string{}, Kept: []string{}, Conflicts: []string{}, Removed: []string{}}
	for _, f := range src.Files {
		if f.Owner != "framework" {
			continue
		}
		curPath := filepath.Join(workspace.Root(root), filepath.FromSlash(f.Path))
		srcPath := filepath.Join(source, filepath.FromSlash(f.Path))
		base := baselineSHA(cur, f.Path)
		curSHA := fileSHA(curPath)
		srcSHA := fileSHA(srcPath)
		switch {
		case curSHA == "":
			rep.Added = append(rep.Added, f.Path)
		case curSHA != base && srcSHA != base:
			rep.Conflicts = append(rep.Conflicts, f.Path)
		case srcSHA != base:
			rep.Updated = append(rep.Updated, f.Path)
		default:
			rep.Kept = append(rep.Kept, f.Path)
		}
	}
	return rep, nil
}

func backupDir(root, id string) string {
	return filepath.Join(workspace.Root(root), "runtime", "backups", id)
}

// newBackupID 分配不与已有备份冲突的 ID；同秒多次升级不得覆盖同一恢复点。
func newBackupID(root string) string {
	base := time.Now().UTC().Format("20060102-150405")
	id := base
	for n := 2; ; n++ {
		if _, err := os.Stat(backupDir(root, id)); err != nil {
			return id
		}
		id = fmt.Sprintf("%s-%d", base, n)
	}
}

func copyInto(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return platform.AtomicWrite(dst, data, 0o644)
}

// Apply 执行升级：备份 → 分类写入 → 冲突保留原文件并生成 .new → 重写 MANIFEST。
func Apply(root, source string) (*Report, error) {
	cur, err := LoadManifest(root)
	if err != nil {
		return nil, err
	}
	src, err := loadSourceManifest(source)
	if err != nil {
		return nil, err
	}
	id := newBackupID(root)
	bdir := backupDir(root, id)
	rep := &Report{BackupID: id, Added: []string{}, Updated: []string{}, Kept: []string{}, Conflicts: []string{}, Removed: []string{}}
	// 备份当前 framework-owned 文件与 MANIFEST。
	for _, f := range cur.Files {
		if f.Owner != "framework" {
			continue
		}
		p := filepath.Join(workspace.Root(root), filepath.FromSlash(f.Path))
		if _, err := os.Stat(p); err == nil {
			if err := copyInto(p, filepath.Join(bdir, filepath.FromSlash(f.Path))); err != nil {
				return rep, err
			}
		}
	}
	if err := copyInto(filepath.Join(workspace.Root(root), "MANIFEST.json"), filepath.Join(bdir, "MANIFEST.json")); err != nil {
		return rep, err
	}

	for _, f := range src.Files {
		if f.Owner != "framework" {
			continue
		}
		curPath := filepath.Join(workspace.Root(root), filepath.FromSlash(f.Path))
		srcPath := filepath.Join(source, filepath.FromSlash(f.Path))
		base := baselineSHA(cur, f.Path)
		curSHA := fileSHA(curPath)
		srcSHA := fileSHA(srcPath)
		switch {
		case curSHA == "":
			if err := copyInto(srcPath, curPath); err != nil {
				return rep, err
			}
			rep.Added = append(rep.Added, f.Path)
		case curSHA != base && srcSHA != base:
			// 双方修改：保留原文件，暂存新版到 .new，生成冲突报告。
			if err := copyInto(srcPath, curPath+".new"); err != nil {
				return rep, err
			}
			rep.Conflicts = append(rep.Conflicts, f.Path)
		case srcSHA != base:
			if err := copyInto(srcPath, curPath); err != nil {
				return rep, err
			}
			rep.Updated = append(rep.Updated, f.Path)
		default:
			rep.Kept = append(rep.Kept, f.Path)
		}
	}

	// 重写 MANIFEST 为来源基线。
	if err := persistence.WriteJSON(filepath.Join(workspace.Root(root), "MANIFEST.json"), src, 0o644); err != nil {
		return rep, err
	}
	if len(rep.Conflicts) > 0 {
		writeConflictReport(root, id, rep.Conflicts)
	}
	pruneBackups(root, 3)
	return rep, nil
}

func writeConflictReport(root, id string, conflicts []string) {
	var b strings.Builder
	fmt.Fprintf(&b, "# Upgrade Conflict Report\n\n- Backup: %s\n\n## 冲突文件（保留原文件，新版见 .new）\n\n", id)
	for _, c := range conflicts {
		fmt.Fprintf(&b, "- %s\n", c)
	}
	_ = platform.AtomicWrite(filepath.Join(workspace.Root(root), "runtime", "backups", id+"-conflicts.md"), []byte(b.String()), 0o644)
}

func pruneBackups(root string, keep int) {
	base := filepath.Join(workspace.Root(root), "runtime", "backups")
	entries, err := os.ReadDir(base)
	if err != nil {
		return
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	sort.Strings(dirs)
	for len(dirs) > keep {
		_ = os.RemoveAll(filepath.Join(base, dirs[0]))
		dirs = dirs[1:]
	}
}

// Rollback 从备份恢复 framework-owned 文件与 MANIFEST，不碰项目数据。
func Rollback(root, backupID string) error {
	bdir := backupDir(root, backupID)
	if _, err := os.Stat(bdir); err != nil {
		return fmt.Errorf("backup %s not found", backupID)
	}
	err := filepath.WalkDir(bdir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(bdir, p)
		return copyInto(p, filepath.Join(workspace.Root(root), rel))
	})
	return err
}

// ListBackups 返回可用备份 ID。
func ListBackups(root string) []string {
	base := filepath.Join(workspace.Root(root), "runtime", "backups")
	entries, err := os.ReadDir(base)
	ids := []string{}
	if err != nil {
		return ids
	}
	for _, e := range entries {
		if e.IsDir() {
			ids = append(ids, e.Name())
		}
	}
	sort.Strings(ids)
	return ids
}
