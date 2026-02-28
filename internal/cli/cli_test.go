package cli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"sqlmagic/internal/app"
	"sqlmagic/internal/query"
)

func TestRunSummaryPrintsOutput(t *testing.T) {
	var out strings.Builder
	var errOut strings.Builder
	var gotConfig string
	var gotHistory string

	deps := Deps{
		RunApp: func(_ context.Context, cfgPath, connOverride, historyPath string) (app.Outcome, error) {
			gotConfig = cfgPath
			gotHistory = historyPath
			return app.Outcome{
				ResultType: query.ResultSummary,
				Summary:    query.Summary{RowsAffected: 2},
			}, nil
		},
		DefaultConfigPath:  func(_ string) (string, error) { return "config.toml", nil },
		DefaultHistoryPath: func(_ string) (string, error) { return "history", nil },
		Stdout:             &out,
		Stderr:             &errOut,
	}

	code := Run([]string{}, deps)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if gotConfig != "config.toml" || gotHistory != "history" {
		t.Fatalf("unexpected paths: %q %q", gotConfig, gotHistory)
	}
	if !strings.Contains(out.String(), "Rows affected: 2") {
		t.Fatalf("expected summary output, got %q", out.String())
	}
}

func TestRunCancelled(t *testing.T) {
	deps := Deps{
		RunApp: func(_ context.Context, _, _, _ string) (app.Outcome, error) {
			return app.Outcome{}, app.ErrCancelled
		},
		DefaultConfigPath:  func(_ string) (string, error) { return "config.toml", nil },
		DefaultHistoryPath: func(_ string) (string, error) { return "history", nil },
		Stdout:             &strings.Builder{},
		Stderr:             &strings.Builder{},
	}

	code := Run([]string{}, deps)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
}

func TestRunError(t *testing.T) {
	var errOut strings.Builder
	deps := Deps{
		RunApp: func(_ context.Context, _, _, _ string) (app.Outcome, error) {
			return app.Outcome{}, errors.New("boom")
		},
		DefaultConfigPath:  func(_ string) (string, error) { return "config.toml", nil },
		DefaultHistoryPath: func(_ string) (string, error) { return "history", nil },
		Stdout:             &strings.Builder{},
		Stderr:             &errOut,
	}

	code := Run([]string{}, deps)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	if !strings.Contains(errOut.String(), "boom") {
		t.Fatalf("expected error output, got %q", errOut.String())
	}
}
