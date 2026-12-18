package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/0xjrr/bigtui/internal/app"
)

func TestMockStartupNeedsNoCredentials(t *testing.T) {
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "missing.json")
	t.Setenv("PATH", "")
	if _, err := newProgram(context.Background(), true, nil, app.Options{PageSize: 100}); err != nil {
		t.Fatalf("offline startup: %v", err)
	}
}

func TestRejectInvalidJobOptions(t *testing.T) {
	for _, opts := range []app.Options{{PageSize: 0}, {PageSize: 10001}, {PageSize: 1, MaxBytesBilled: -1}} {
		if _, err := newProgram(context.Background(), true, nil, opts); err == nil {
			t.Fatalf("accepted %+v", opts)
		}
	}
}

func TestStartupFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	opts := app.Options{PageSize: 3, Project: "sandbox-reporting", SQLFile: filepath.Join(dir, "example.sql")}
	if _, err := newProgram(context.Background(), true, nil, opts); err == nil {
		t.Fatal("missing file accepted")
	}
	if err := os.WriteFile(opts.SQLFile, []byte("SELECT 1;"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := newProgram(context.Background(), true, nil, opts); err != nil {
		t.Fatal(err)
	}
}
