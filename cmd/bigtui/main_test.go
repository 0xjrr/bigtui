package main

import (
	"context"
	"flag"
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

func TestExplicitCLIOverrides(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
	root, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "bigtui", "config.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("theme='light'\nhistory=true\nrestore_session=true\npage_size=42\nmax_bytes_billed=100\nvim=true"), 0600); err != nil {
		t.Fatal(err)
	}
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	cli := app.DefaultOptions()
	fs.BoolVar(&cli.History, "history", false, "")
	fs.BoolVar(&cli.Restore, "restore-session", false, "")
	fs.IntVar(&cli.PageSize, "page-size", 100, "")
	fs.Int64Var(&cli.MaxBytesBilled, "max-bytes-billed", 0, "")
	if err := fs.Parse([]string{"--history=false", "--restore-session=false", "--page-size=100", "--max-bytes-billed=0"}); err != nil {
		t.Fatal(err)
	}
	o, err := options(fs, cli, false)
	if err != nil || o.History || o.Restore || o.MaxBytesBilled != 0 || o.PageSize != 100 || !o.Vim || o.Theme != "light" {
		t.Fatal(o, err)
	}
	if err := os.WriteFile(path, []byte("theme=["), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := options(fs, cli, false); err == nil {
		t.Fatal("invalid configuration accepted")
	}
	if o, err = options(fs, cli, true); err != nil || o.Theme != "dark" || o.Vim {
		t.Fatal(o, err)
	}
}
