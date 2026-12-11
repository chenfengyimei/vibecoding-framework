package git

import (
	"fmt"
	"strings"

	"github.com/chenfengyimei/vibecoding-framework/internal/config"
)

// Decision 是权限裁决结果。
type Decision struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason,omitempty"`
}

// Check 按 SPEC §8.6 权限矩阵裁决操作。安全底线不可被配置放宽。
func Check(op string, cfg config.Config) Decision {
	switch strings.ToLower(op) {
	case "force-push":
		if cfg.Git.AllowForcePush {
			return Decision{Allowed: true}
		}
		return Decision{Reason: "force push is forbidden by safety floor"}
	case "reset-hard":
		if cfg.Git.AllowResetHard {
			return Decision{Allowed: true}
		}
		return Decision{Reason: "reset --hard is forbidden by safety floor"}
	case "clean":
		return Decision{Reason: "git clean is forbidden by default"}
	case "delete-branch":
		if cfg.Git.DeleteMergedBranches {
			return Decision{Allowed: true}
		}
		return Decision{Reason: "deleting branches is forbidden by default"}
	case "rewrite-history":
		return Decision{Reason: "rewriting shared history is forbidden"}
	case "push-protected":
		return Decision{Reason: "pushing protected branches is not allowed by default"}
	case "add-dependency":
		if cfg.Security.AllowDependencyAdditions {
			return Decision{Allowed: true}
		}
		return Decision{Reason: "adding dependencies requires security.allow_dependency_additions"}
	case "production-command":
		if cfg.Security.AllowProductionCommands {
			return Decision{Allowed: true}
		}
		return Decision{Reason: "production commands are forbidden by safety floor"}
	case "external-publish":
		if cfg.Security.AllowExternalPublish {
			return Decision{Allowed: true}
		}
		return Decision{Reason: "external publish is forbidden by safety floor"}
	default:
		return Decision{Allowed: true}
	}
}

// IsProtected 判断分支是否受保护（支持 release/* 通配）。
func IsProtected(branch string, cfg config.Config) bool {
	for _, p := range cfg.Git.ProtectedBranches {
		if strings.HasSuffix(p, "/*") {
			if strings.HasPrefix(branch, strings.TrimSuffix(p, "*")) {
				return true
			}
		} else if branch == p {
			return true
		}
	}
	return false
}

// EnsureAllowed 在裁决拒绝时返回错误。
func EnsureAllowed(op string, cfg config.Config) error {
	d := Check(op, cfg)
	if !d.Allowed {
		return fmt.Errorf("operation %s blocked: %s", op, d.Reason)
	}
	return nil
}
