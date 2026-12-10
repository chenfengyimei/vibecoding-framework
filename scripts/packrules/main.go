// Command packrules 生成模式 B 规则包 zip（构建期工具，纯标准库）。
package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
	"github.com/chenfengyimei/vibecoding-framework/resources"
)

func main() {
	version := flag.String("version", "", "规则版本（默认读仓库 VERSION）")
	outDir := flag.String("out", "dist", "输出目录")
	flag.Parse()

	ver := *version
	if ver == "" {
		data, err := os.ReadFile("VERSION")
		if err != nil {
			exit(err)
		}
		ver = strings.TrimSpace(string(data))
	}
	if ver == "" {
		exit(fmt.Errorf("empty rules version"))
	}

	staging, err := os.MkdirTemp("", "vcf-rules-")
	if err != nil {
		exit(err)
	}
	defer os.RemoveAll(staging)

	if _, err := workspace.Materialize(resources.FS, staging, workspace.Options{Mode: "b", RulesVersion: ver}); err != nil {
		exit(err)
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		exit(err)
	}
	dest := filepath.Join(*outDir, "vcf-rules-v"+ver+".zip")
	if err := pack(staging, dest); err != nil {
		exit(err)
	}

	data, err := os.ReadFile(dest)
	if err != nil {
		exit(err)
	}
	h := sha256.Sum256(data)
	fmt.Printf("%s\nsha256=%s\n", dest, hex.EncodeToString(h[:]))
}

// pack 只打包 .vibecoding/（不含 bin/）与 AGENTS 区块模板；不写入用户 AGENTS.md。
func pack(staging, dest string) error {
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := zip.NewWriter(f)

	base := filepath.Join(staging, workspace.DirName)
	err = filepath.WalkDir(base, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(staging, p)
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(rel)
		if d.IsDir() {
			return nil
		}
		if strings.HasPrefix(slash, workspace.DirName+"/bin/") {
			return nil
		}
		return addFile(zw, p, slash)
	})
	if err != nil {
		zw.Close()
		return err
	}
	if err := addFile(zw, filepath.Join(staging, "AGENTS.md"), "AGENTS.vcf-block.md"); err != nil {
		zw.Close()
		return err
	}
	return zw.Close()
}

func addFile(zw *zip.Writer, src, name string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	w, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func exit(err error) {
	fmt.Fprintln(os.Stderr, "packrules:", err)
	os.Exit(1)
}
