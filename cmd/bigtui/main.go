package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/0xjrr/bigtui/internal/app"
	"github.com/0xjrr/bigtui/internal/auth"
	"github.com/0xjrr/bigtui/internal/bigquery"
	"github.com/0xjrr/bigtui/internal/project"
	tea "github.com/charmbracelet/bubbletea"
)

var version = "1.3.0-dev"

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	projectID := flag.String("project", "", "initial billing project ID")
	file := flag.String("file", "", "open a SQL file without executing it")
	flag.StringVar(file, "sql-file", "", "alias for --file")
	history := flag.Bool("history", false, "enable private local run history")
	mock := flag.Bool("mock", false, "use offline sample data and simulated query results")
	limit := flag.Int64("max-bytes-billed", 0, "maximum bytes billed per query (0 uses the project default)")
	size := flag.Int("page-size", 100, "rows per page (1–10000)")
	flag.Parse()
	if *showVersion {
		fmt.Println("bigtui", version)
		return
	}

	if err := run(context.Background(), *mock, app.Options{Project: *projectID, SQLFile: *file, History: *history, PageSize: *size, MaxBytesBilled: *limit}); err != nil {
		fmt.Fprintf(os.Stderr, "bigtui: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, mock bool, opts app.Options) error {
	client := &bigquery.CloudClient{}
	defer client.Close()
	program, err := newProgram(ctx, mock, client, opts)
	if err != nil {
		return err
	}
	_, err = program.Run()
	return err
}

func newProgram(ctx context.Context, mock bool, client *bigquery.CloudClient, opts app.Options) (*tea.Program, error) {
	if opts.PageSize < 1 || opts.PageSize > 10000 {
		return nil, fmt.Errorf("page size must be between 1 and 10000")
	}
	if opts.MaxBytesBilled < 0 {
		return nil, fmt.Errorf("maximum bytes billed cannot be negative")
	}
	if opts.SQLFile != "" {
		b, err := os.ReadFile(opts.SQLFile)
		if err != nil {
			return nil, err
		}
		opts.SQL = string(b)
	}
	if mock {
		return app.NewProgram(bigquery.DemoClient{}, project.MockProjects(), nil, opts), nil
	}
	if err := auth.EnsureApplicationDefaultCredentials(ctx); err != nil {
		return nil, err
	}
	loader, err := project.NewLoader(ctx)
	if err != nil {
		return nil, err
	}
	return app.NewProgram(client, nil, loader, opts), nil
}
