package platform

import (
	"testing"
	"time"
)

func TestAcquireRelease(t *testing.T) {
	dir := t.TempDir()
	l, err := AcquireLock(dir, "task", "agentA", time.Minute, time.Second)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	if l.Info().Holder != "agentA" {
		t.Fatalf("holder = %s", l.Info().Holder)
	}
	// 第二次获取应忙。
	if _, err := AcquireLock(dir, "task", "agentB", time.Minute, 200*time.Millisecond); err == nil {
		t.Fatal("expected busy error")
	}
	if err := l.Release(); err != nil {
		t.Fatalf("release: %v", err)
	}
	l2, err := AcquireLock(dir, "task", "agentB", time.Minute, time.Second)
	if err != nil {
		t.Fatalf("re-acquire after release: %v", err)
	}
	l2.Release()
}

func TestStaleLockReclaimed(t *testing.T) {
	dir := t.TempDir()
	l, err := AcquireLock(dir, "task", "agentA", 50*time.Millisecond, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	// 不释放，等待过期后被回收。
	time.Sleep(80 * time.Millisecond)
	l2, err := AcquireLock(dir, "task", "agentB", time.Minute, time.Second)
	if err != nil {
		t.Fatalf("stale lock not reclaimed: %v", err)
	}
	l.Release()
	l2.Release()
}
