package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"sqlmagic/internal/app"
	"sqlmagic/internal/query"
)

type Deps struct {
	RunApp             func(ctx context.Context, cfgPath, connOverride, historyPath string) (app.Outcome, error)
	DefaultConfigPath  func(home string) (string, error)
	DefaultHistoryPath func(home string) (string, error)
	Stdout             io.Writer
	Stderr             io.Writer
}

func Run(args []string, deps Deps) int {
	deps = withDefaults(deps)

	fs := flag.NewFlagSet("sqlmagic", flag.ContinueOnError)
	fs.SetOutput(deps.Stderr)

	var cfgPath string
	var connName string
	fs.StringVar(&cfgPath, "config", "", "path to config file")
	fs.StringVar(&connName, "conn", "", "connection name")

	if err := fs.Parse(args); err != nil {
		return 1
	}

	if cfgPath == "" {
		path, err := deps.DefaultConfigPath("")
		if err != nil {
			fmt.Fprintln(deps.Stderr, err)
			return 1
		}
		cfgPath = path
	}

	historyPath, err := deps.DefaultHistoryPath("")
	if err != nil {
		fmt.Fprintln(deps.Stderr, err)
		return 1
	}

	result, err := deps.RunApp(context.Background(), cfgPath, connName, historyPath)
	if err != nil {
		if errors.Is(err, app.ErrCancelled) {
			return 0
		}
		fmt.Fprintln(deps.Stderr, err)
		return 1
	}

	if result.ResultType == query.ResultSummary {
		if result.Summary.Elapsed > 0 {
			fmt.Fprintf(deps.Stdout, "Rows affected: %d (%s)\n", result.Summary.RowsAffected, result.Summary.Elapsed)
		} else {
			fmt.Fprintf(deps.Stdout, "Rows affected: %d\n", result.Summary.RowsAffected)
		}
	}

	return 0
}

func withDefaults(deps Deps) Deps {
	if deps.RunApp == nil {
		deps.RunApp = func(ctx context.Context, cfgPath, connOverride, historyPath string) (app.Outcome, error) {
			return app.Run(ctx, cfgPath, connOverride, historyPath, app.Deps{})
		}
	}
	if deps.DefaultConfigPath == nil {
		deps.DefaultConfigPath = app.DefaultConfigPath
	}
	if deps.DefaultHistoryPath == nil {
		deps.DefaultHistoryPath = app.DefaultHistoryPath
	}
	if deps.Stdout == nil {
		deps.Stdout = os.Stdout
	}
	if deps.Stderr == nil {
		deps.Stderr = os.Stderr
	}
	return deps
}
