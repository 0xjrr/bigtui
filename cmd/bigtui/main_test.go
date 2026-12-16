package main

import (
	"context"
	"testing"
)

func TestMockStartupNeedsNoCredentials(t *testing.T) {
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "missing.json")
	t.Setenv("PATH", "")
	if _, err := newProgram(context.Background(), true); err != nil {
		t.Fatalf("offline startup: %v", err)
	}
}
