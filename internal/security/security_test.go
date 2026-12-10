package security

import "testing"

func TestIsSensitivePath(t *testing.T) {
	sensitive := []string{".env", ".env.local", "id_rsa", "server.key", "cert.pem", "creds.pfx", "app/credentials.json", "secrets.yaml"}
	for _, p := range sensitive {
		if !IsSensitivePath(p) {
			t.Errorf("expected sensitive: %s", p)
		}
	}
	safe := []string{"main.go", "README.md", "config/default.json", "src/app.ts", "package.json"}
	for _, p := range safe {
		if IsSensitivePath(p) {
			t.Errorf("expected safe: %s", p)
		}
	}
}

func TestIsDangerousGitOp(t *testing.T) {
	for _, op := range []string{"force-push", "reset-hard", "clean", "delete-branch", "rewrite-history"} {
		if !IsDangerousGitOp(op) {
			t.Errorf("expected dangerous: %s", op)
		}
	}
	for _, op := range []string{"status", "commit", "push", "merge"} {
		if IsDangerousGitOp(op) {
			t.Errorf("expected safe: %s", op)
		}
	}
}
