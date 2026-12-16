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

func main() {
	mock := flag.Bool("mock", false, "use offline sample data and simulated query results")
	flag.Parse()

	if err := run(context.Background(), *mock); err != nil {
		fmt.Fprintf(os.Stderr, "bigtui: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, mock bool) error {
	program, err := newProgram(ctx, mock)
	if err != nil {
		return err
	}
	_, err = program.Run()
	return err
}

func newProgram(ctx context.Context, mock bool) (*tea.Program, error) {
	if mock {
		return app.NewWithProjects(bigquery.OfflineClient{}, project.MockProjects()), nil
	}
	if err := auth.EnsureApplicationDefaultCredentials(ctx); err != nil {
		return nil, err
	}
	client, err := bigquery.NewClient(ctx)
	if err != nil {
		return nil, err
	}
	loader, err := project.NewLoader(ctx)
	if err != nil {
		return nil, err
	}
	return app.NewWithLoader(client, loader), nil
}
