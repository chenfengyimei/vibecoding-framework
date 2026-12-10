package stats

import "testing"

func TestSum(t *testing.T) {
	if got := Sum([]int{1, 2, 3}); got != 6 {
		t.Fatalf("Sum = %d, want 6", got)
	}
}

func TestMax(t *testing.T) {
	if got := Max([]int{3, 9, 2}); got != 9 {
		t.Fatalf("Max = %d, want 9", got)
	}
}

func TestMaxAllNegative(t *testing.T) {
	if got := Max([]int{-5, -2, -9}); got != -2 {
		t.Fatalf("Max = %d, want -2", got)
	}
}
