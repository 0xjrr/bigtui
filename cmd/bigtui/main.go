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
	"github.com/0xjrr/bigtui/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
)

var version = "1.4.0-dev"

func main() {
	if err := start(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "bigtui: %v\n", err)
		os.Exit(1)
	}
}

func start(args []string) error {
	fs := flag.NewFlagSet("bigtui", flag.ContinueOnError)
	showVersion := fs.Bool("version", false, "print version and exit")
	mock := fs.Bool("mock", false, "use offline sample data and simulated query results")
	noConfig := fs.Bool("no-config", false, "ignore config.toml and use built-in defaults")
	cli := app.DefaultOptions()
	fs.StringVar(&cli.Project, "project", "", "initial billing project ID")
	fs.StringVar(&cli.SQLFile, "file", "", "open a SQL file without executing it")
	fs.StringVar(&cli.SQLFile, "sql-file", "", "alias for --file")
	fs.BoolVar(&cli.History, "history", false, "enable private local run history")
	fs.BoolVar(&cli.Restore, "restore-session", false, "save drafts and restore open tabs and layout")
	fs.BoolVar(&cli.Vim, "vim", false, "enable Vim-style editor navigation")
	fs.StringVar(&cli.Theme, "theme", cli.Theme, "dark, light or terminal")
	fs.Int64Var(&cli.MaxBytesBilled, "max-bytes-billed", 0, "maximum bytes billed per query (0 uses the project default)")
	fs.IntVar(&cli.PageSize, "page-size", cli.PageSize, "rows per page (1–10000)")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if *showVersion {
		fmt.Println("bigtui", version)
		return nil
	}
	opts, err := options(fs, cli, *noConfig)
	if err != nil {
		return err
	}
	return run(context.Background(), *mock, opts)
}

func options(fs *flag.FlagSet, cli app.Options, noConfig bool) (app.Options, error) {
	if noConfig {
		return cli, nil
	}
	opts, err := app.LoadOptions()
	if err != nil {
		return opts, err
	}
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "project":
			opts.Project = cli.Project
		case "file", "sql-file":
			opts.SQLFile = cli.SQLFile
		case "history":
			opts.History = cli.History
		case "restore-session":
			opts.Restore = cli.Restore
		case "theme":
			opts.Theme = cli.Theme
		case "vim":
			opts.Vim = cli.Vim
		case "page-size":
			opts.PageSize = cli.PageSize
		case "max-bytes-billed":
			opts.MaxBytesBilled = cli.MaxBytesBilled
		}
	})
	return opts, nil
}

func run(ctx context.Context, mock bool, opts app.Options) error {
	if err := theme.Use(opts.Theme); err != nil {
		return err
	}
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
