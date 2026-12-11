package version

import (
	"os"
	"strings"
	"testing"
)

// 发版时 VERSION、CLI、规则三者必须同步；release.yml 只校验 tag 与 VERSION，这里守住另外两个。
func TestVersionMatchesVERSIONFile(t *testing.T) {
	data, err := os.ReadFile("../../VERSION")
	if err != nil {
		t.Fatal(err)
	}
	v := strings.TrimSpace(string(data))
	if v != CLI {
		t.Errorf("VERSION file %q != version.CLI %q", v, CLI)
	}
	if v != Rules {
		t.Errorf("VERSION file %q != version.Rules %q", v, Rules)
	}
}
