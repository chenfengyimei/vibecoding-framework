package cli

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestVersionJSON(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"version", "--json"}, &out, &errOut)
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d; stderr=%s", code, ExitOK, errOut.String())
	}
	var r Result
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out.String())
	}
	if !r.OK || r.Command != "version" || r.ErrorCode != 0 {
		t.Fatalf("unexpected result: %+v", r)
	}
	if r.Details["cli"] != CLIVersion || r.Details["rules"] != RulesVersion {
		t.Fatalf("version details mismatch: %+v", r.Details)
	}
}

func TestVersionText(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"version"}, &out, &errOut)
	if code != ExitOK {
		t.Fatalf("exit code = %d", code)
	}
	if !bytes.Contains(out.Bytes(), []byte(CLIVersion)) {
		t.Fatalf("text output missing version: %s", out.String())
	}
}

func TestUnknownCommand(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"nope", "--json"}, &out, &errOut)
	if code != ExitUsage {
		t.Fatalf("exit code = %d, want %d", code, ExitUsage)
	}
	var r Result
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if r.OK || r.ErrorCode != ExitUsage {
		t.Fatalf("unexpected result: %+v", r)
	}
}

func TestUnknownFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--bogus"}, &out, &errOut)
	if code != ExitUsage {
		t.Fatalf("exit code = %d, want %d", code, ExitUsage)
	}
}

func TestTimeoutValidation(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"version", "--timeout", "abc"}, &out, &errOut)
	if code != ExitUsage {
		t.Fatalf("exit code = %d, want %d", code, ExitUsage)
	}
}

func TestHelp(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"help"}, &out, &errOut)
	if code != ExitOK || !bytes.Contains(out.Bytes(), []byte("vcf")) {
		t.Fatalf("help failed: code=%d out=%s", code, out.String())
	}
}
