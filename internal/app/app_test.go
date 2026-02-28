package app

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"sqlmagic/internal/config"
	"sqlmagic/internal/query"
)

type fakeUI struct {
	selected  string
	sql       string
	cancelled bool
	err       error
}

func (f fakeUI) Run(_ []string, _ string, _ map[string]config.Sqls) (string, string, bool, error) {
	return f.selected, f.sql, f.cancelled, f.err
}

func TestRunRowsPipesToCvslens(t *testing.T) {
	var piped string
	var history string

	deps := Deps{
		LoadConfig: func(_ string) (*config.Config, error) {
			return &config.Config{
				Connections: map[string]config.Connection{
					"prod": {Type: "sqlite", Path: "/tmp/test.db"},
				},
			}, nil
		},
		ResolveConnection: func(cfg *config.Config, requested string) (string, config.Connection, bool, error) {
			conn := cfg.Connections["prod"]
			return "prod", conn, false, nil
		},
		UI: fakeUI{selected: "prod", sql: "select 1"},
		RunQuery: func(_ context.Context, _ config.Connection, _ string) (query.Result, error) {
			return query.Result{Type: query.ResultRows, CSV: strings.NewReader("a,b\n1,2\n")}, nil
		},
		PipeToCsvlens: func(r io.Reader) error {
			data, _ := io.ReadAll(r)
			piped = string(data)
			return nil
		},
		AppendHistory: func(_ string, sql string) error {
			history = sql
			return nil
		},
	}

	result, err := Run(context.Background(), "config.toml", "", "history", deps)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.ResultType != query.ResultRows {
		t.Fatalf("expected ResultRows, got %v", result.ResultType)
	}
	if piped == "" {
		t.Fatalf("expected piped data")
	}
	if history != "select 1" {
		t.Fatalf("expected history to record SQL")
	}
}

func TestRunSummaryDoesNotPipe(t *testing.T) {
	var piped bool

	deps := Deps{
		LoadConfig: func(_ string) (*config.Config, error) {
			return &config.Config{
				Connections: map[string]config.Connection{
					"prod": {Type: "sqlite", Path: "/tmp/test.db"},
				},
			}, nil
		},
		ResolveConnection: func(cfg *config.Config, requested string) (string, config.Connection, bool, error) {
			conn := cfg.Connections["prod"]
			return "prod", conn, false, nil
		},
		UI: fakeUI{selected: "prod", sql: "update items set name='x'"},
		RunQuery: func(_ context.Context, _ config.Connection, _ string) (query.Result, error) {
			return query.Result{
				Type: query.ResultSummary,
				Summary: query.Summary{
					RowsAffected: 2,
					Elapsed:      20 * time.Millisecond,
				},
			}, nil
		},
		PipeToCsvlens: func(_ io.Reader) error {
			piped = true
			return nil
		},
		AppendHistory: func(_ string, _ string) error {
			return nil
		},
	}

	result, err := Run(context.Background(), "config.toml", "", "history", deps)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.ResultType != query.ResultSummary {
		t.Fatalf("expected ResultSummary, got %v", result.ResultType)
	}
	if piped {
		t.Fatalf("did not expect piping for summary")
	}
}

func TestRunCancelled(t *testing.T) {
	deps := Deps{
		LoadConfig: func(_ string) (*config.Config, error) {
			return &config.Config{
				Connections: map[string]config.Connection{
					"prod": {Type: "sqlite", Path: "/tmp/test.db"},
				},
			}, nil
		},
		ResolveConnection: func(cfg *config.Config, requested string) (string, config.Connection, bool, error) {
			conn := cfg.Connections["prod"]
			return "prod", conn, false, nil
		},
		UI: fakeUI{cancelled: true},
	}

	_, err := Run(context.Background(), "config.toml", "", "history", deps)
	if !errors.Is(err, ErrCancelled) {
		t.Fatalf("expected ErrCancelled, got %v", err)
	}
}

func TestDefaultPaths(t *testing.T) {
	configPath, err := DefaultConfigPath("/home/test")
	if err != nil {
		t.Fatalf("DefaultConfigPath: %v", err)
	}
	if configPath != "/home/test/.config/sqlmagic/config.toml" {
		t.Fatalf("unexpected config path: %q", configPath)
	}

	historyPath, err := DefaultHistoryPath("/home/test")
	if err != nil {
		t.Fatalf("DefaultHistoryPath: %v", err)
	}
	if historyPath != "/home/test/.config/sqlmagic/history" {
		t.Fatalf("unexpected history path: %q", historyPath)
	}
}
