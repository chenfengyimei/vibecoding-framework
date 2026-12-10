package update

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// DefaultRepo 是框架发布仓库。
const DefaultRepo = "chenfengyimei/vibecoding-framework"

// ErrInvalidArgument 标记 --repo/--release 取值非法：属用法错误（退出码 2），不是前置条件失败。
var ErrInvalidArgument = errors.New("invalid argument")

var (
	repoPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	tagPattern  = regexp.MustCompile(`^[A-Za-z0-9_.+-]+$`)
)

const maxAssetBytes = 64 << 20

type releaseAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

type releaseInfo struct {
	TagName string         `json:"tag_name"`
	Assets  []releaseAsset `json:"assets"`
}

// FetchRelease 下载规则包并按 SHA256SUMS 校验，解压后返回可用作 --source 的目录。
// 调用方负责执行 cleanup。tag 为 "latest" 时取最新 Release。
func FetchRelease(repo, tag string, timeout time.Duration) (string, func(), error) {
	if !repoPattern.MatchString(repo) {
		return "", nil, fmt.Errorf("%w: repo %q", ErrInvalidArgument, repo)
	}
	if tag != "latest" && !tagPattern.MatchString(tag) {
		return "", nil, fmt.Errorf("%w: tag %q", ErrInvalidArgument, tag)
	}
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	client := &http.Client{Timeout: timeout}

	endpoint := "https://api.github.com/repos/" + repo + "/releases/latest"
	if tag != "latest" {
		endpoint = "https://api.github.com/repos/" + repo + "/releases/tags/" + tag
	}
	var info releaseInfo
	if err := getJSON(client, endpoint, &info); err != nil {
		return "", nil, err
	}

	var zipURL, zipName, sumsURL string
	for _, a := range info.Assets {
		switch {
		case strings.HasPrefix(a.Name, "vcf-rules-") && strings.HasSuffix(a.Name, ".zip"):
			zipURL, zipName = a.URL, a.Name
		case a.Name == "SHA256SUMS":
			sumsURL = a.URL
		}
	}
	if zipURL == "" || sumsURL == "" {
		return "", nil, fmt.Errorf("release %s has no rules package or SHA256SUMS", info.TagName)
	}

	tmp, err := os.MkdirTemp("", "vcf-release-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(tmp) }

	sums, err := download(client, sumsURL, filepath.Join(tmp, "SHA256SUMS"))
	if err != nil {
		return "", cleanup, err
	}
	zipPath := filepath.Join(tmp, zipName)
	pkg, err := download(client, zipURL, zipPath)
	if err != nil {
		return "", cleanup, err
	}
	want, err := sumFor(string(sums), zipName)
	if err != nil {
		return "", cleanup, err
	}
	got := sha256.Sum256(pkg)
	if hex.EncodeToString(got[:]) != want {
		return "", cleanup, fmt.Errorf("sha256 mismatch for rules package")
	}

	dest := filepath.Join(tmp, "extracted")
	if err := unzip(zipPath, dest); err != nil {
		return "", cleanup, err
	}
	source := filepath.Join(dest, ".vibecoding")
	if _, err := os.Stat(filepath.Join(source, "MANIFEST.json")); err != nil {
		return "", cleanup, fmt.Errorf("rules package has no .vibecoding/MANIFEST.json")
	}
	return source, cleanup, nil
}

func getJSON(client *http.Client, url string, v any) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("release lookup failed: %s", resp.Status)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, maxAssetBytes)).Decode(v)
}

func download(client *http.Client, url, dest string) ([]byte, error) {
	if !strings.HasPrefix(url, "https://") {
		return nil, fmt.Errorf("refusing non-https asset url")
	}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed: %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAssetBytes))
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(dest, data, 0o644); err != nil {
		return nil, err
	}
	return data, nil
}

// sumFor 从 SHA256SUMS 中取指定文件的期望哈希。
func sumFor(sums, name string) (string, error) {
	for _, line := range strings.Split(sums, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		if strings.TrimPrefix(fields[1], "*") == name {
			return strings.ToLower(fields[0]), nil
		}
	}
	return "", fmt.Errorf("SHA256SUMS has no entry for %s", name)
}

// unzip 解压并拒绝越界路径（zip slip）。
func unzip(src, dest string) error {
	zr, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		clean := path.Clean(f.Name)
		if strings.HasPrefix(clean, "/") || clean == ".." || strings.HasPrefix(clean, "../") ||
			filepath.VolumeName(filepath.FromSlash(clean)) != "" {
			return fmt.Errorf("unsafe path in rules package: %s", f.Name)
		}
		target := filepath.Join(dest, filepath.FromSlash(clean))
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		data, err := io.ReadAll(io.LimitReader(rc, maxAssetBytes))
		rc.Close()
		if err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
