// Package security 提供敏感路径识别与危险操作分级，供 git/testing/bootstrap 调用。
package security

import (
	"path/filepath"
	"strings"
)

// sensitiveNames 是禁止读取内容或提交的敏感文件名片段（小写匹配）。
var sensitiveNames = []string{
	".env", ".env.", "id_rsa", "id_dsa", "id_ecdsa", "id_ed25519",
	"credentials", "secret", "secrets", ".npmrc", ".pypirc",
}

// sensitiveExts 是敏感扩展名。
var sensitiveExts = []string{".pem", ".key", ".pfx", ".p12", ".keystore"}

// IsSensitivePath 判断路径是否疑似密钥/凭证文件。只基于名称，不读取内容。
func IsSensitivePath(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	for _, n := range sensitiveNames {
		if strings.Contains(base, n) {
			return true
		}
	}
	ext := strings.ToLower(filepath.Ext(base))
	for _, e := range sensitiveExts {
		if ext == e {
			return true
		}
	}
	return false
}

// dangerousGitOps 是默认禁止的危险 Git 操作。
var dangerousGitOps = map[string]bool{
	"force-push":      true,
	"reset-hard":      true,
	"clean":           true,
	"delete-branch":   true,
	"rewrite-history": true,
}

// IsDangerousGitOp 判断操作是否属于默认禁止类。
func IsDangerousGitOp(op string) bool {
	return dangerousGitOps[strings.ToLower(op)]
}

// SafetyFloorKeys 是配置中不可被放宽为 true 的安全底线键（dot 路径）。
var SafetyFloorKeys = []string{
	"git.allow_force_push",
	"git.allow_reset_hard",
	"git.delete_merged_branches",
	"security.allow_production_commands",
	"security.allow_external_publish",
}

// SafetyFloorTrueKeys 是反向底线：必须保持 true，关掉等于放弃隔离保护。
var SafetyFloorTrueKeys = []string{
	"agents.require_disjoint_paths",
}
