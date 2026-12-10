package git

import (
	"strings"
	"testing"
	"time"
)

// --timeout 必须真正作用到 Git 调用，而不是只被解析。
func TestSetTimeoutApplies(t *testing.T) {
	orig := defaultTimeout
	defer func() { defaultTimeout = orig }()

	SetTimeout(time.Nanosecond)
	if _, err := Version(); err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("expected timeout with 1ns budget, got %v", err)
	}

	SetTimeout(0)
	if defaultTimeout != time.Nanosecond {
		t.Fatal("non-positive timeout must be ignored")
	}

	SetTimeout(30 * time.Second)
	if _, err := Version(); err != nil {
		t.Fatalf("restored timeout should work: %v", err)
	}
}
