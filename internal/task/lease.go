package task

import (
	"fmt"
	"time"
)

// Expired 判断租约是否过期。
func Expired(l Lease) bool {
	return !l.ExpiresAt.IsZero() && time.Now().UTC().After(l.ExpiresAt)
}

// AcquireLease 获取租约。他人持有且未过期时拒绝（退出码 8）。
func AcquireLease(root, id, holder string, minutes int) (*Task, error) {
	t, err := Load(root, id)
	if err != nil {
		return nil, err
	}
	if t.Lease.Holder != "" && t.Lease.Holder != holder && !Expired(t.Lease) {
		return nil, fmt.Errorf("lease held by %s", t.Lease.Holder)
	}
	now := time.Now().UTC()
	t.Lease = Lease{Holder: holder, HeartbeatAt: now, ExpiresAt: now.Add(time.Duration(minutes) * time.Minute)}
	t.Rev++
	t.UpdatedAt = now
	if err := Save(root, t, t.Rev-1); err != nil {
		return nil, err
	}
	return t, nil
}

// RenewLease 续租，仅持有者可续。
func RenewLease(root, id, holder string, minutes int) (*Task, error) {
	t, err := Load(root, id)
	if err != nil {
		return nil, err
	}
	if t.Lease.Holder != holder {
		return nil, fmt.Errorf("lease held by %s, not %s", t.Lease.Holder, holder)
	}
	now := time.Now().UTC()
	t.Lease.HeartbeatAt = now
	t.Lease.ExpiresAt = now.Add(time.Duration(minutes) * time.Minute)
	t.Rev++
	t.UpdatedAt = now
	if err := Save(root, t, t.Rev-1); err != nil {
		return nil, err
	}
	return t, nil
}

// ReleaseLease 释放租约。
func ReleaseLease(root, id, holder string) (*Task, error) {
	t, err := Load(root, id)
	if err != nil {
		return nil, err
	}
	if t.Lease.Holder != holder {
		return nil, fmt.Errorf("lease held by %s, not %s", t.Lease.Holder, holder)
	}
	t.Lease = Lease{}
	t.Rev++
	t.UpdatedAt = time.Now().UTC()
	if err := Save(root, t, t.Rev-1); err != nil {
		return nil, err
	}
	return t, nil
}
