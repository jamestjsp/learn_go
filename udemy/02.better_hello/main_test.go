package main

import (
	"testing"
)

func TestGreet(t *testing.T) {
	want := "Hello, Universe"
	got := greet()

	if got != want {
		t.Errorf("greeet() = %v, want %v", got, want)
	}
}
