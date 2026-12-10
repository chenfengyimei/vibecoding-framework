package main

import "testing"

func TestGreet(t *testing.T) {
	if got := greet("VCF"); got != "Hello, VCF!" {
		t.Fatalf("greet() = %q, want %q", got, "Hello, VCF!")
	}
}