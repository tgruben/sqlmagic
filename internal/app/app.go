package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"sqlmagic/internal/config"
	"sqlmagic/internal/connections"
	"sqlmagic/internal/history"
	"sqlmagic/internal/query"
	"sqlmagic/internal/runner"
	"sqlmagic/internal/tui"
)

var ErrCancelled = errors.New("cancelled")

type UI interface {
	Run(connections []string, preselected string, sqls map[string]config.Sqls) (string, string, bool, error)
}

type Deps struct {
	LoadConfig        func(path string) (*config.Config, error)
	ResolveConnection func(cfg *config.Config, requested string) (string, config.Connection, bool, error)
	ConnectionNames   func(cfg *config.Config) []string
	UI                UI
	RunQuery          func(ctx context.Context, conn config.Connection, sql string) (query.Result, error)
	PipeToCsvlens     func(reader io.Reader) error
	AppendHistory     func(path string, sql string) error
}

type Outcome struct {
	ResultType query.ResultType
	Summary    query.Summary
}

func Run(ctx context.Context, cfgPath string, connOverride string, historyPath string, deps Deps) (Outcome, error) {
	deps = withDefaults(deps)

	cfg, err := deps.LoadConfig(cfgPath)
	if err != nil {
		return Outcome{}, err
	}

	name, _, needsPicker, err := deps.ResolveConnection(cfg, connOverride)
	if err != nil {
		return Outcome{}, err
	}

	connectionsList := deps.ConnectionNames(cfg)
	preselected := ""
	if !needsPicker {
		preselected = name
	}

	sqlsConfigs := make(map[string]config.Sqls, len(cfg.Connections))
	for name, conn := range cfg.Connections {
		if conn.Sqls != nil {
			sqlsConfigs[name] = *conn.Sqls
		}
	}

	selected, sqlText, cancelled, err := deps.UI.Run(connectionsList, preselected, sqlsConfigs)
	if err != nil {
		return Outcome{}, err
	}
	if cancelled {
		return Outcome{}, ErrCancelled
	}
	if selected == "" {
		selected = preselected
	}
	if selected == "" {
		return Outcome{}, errors.New("no connection selected")
	}

	conn, ok := cfg.Connections[selected]
	if !ok {
		return Outcome{}, fmt.Errorf("connection %q not found", selected)
	}

	sqlText = strings.TrimSpace(sqlText)
	if sqlText == "" {
		return Outcome{}, errors.New("sql is empty")
	}

	if err := deps.AppendHistory(historyPath, sqlText); err != nil {
		return Outcome{}, err
	}

	result, err := deps.RunQuery(ctx, conn, sqlText)
	if err != nil {
		return Outcome{}, err
	}

	if result.Type == query.ResultRows {
		if err := deps.PipeToCsvlens(result.CSV); err != nil {
			return Outcome{}, err
		}
		return Outcome{ResultType: query.ResultRows}, nil
	}

	return Outcome{ResultType: query.ResultSummary, Summary: result.Summary}, nil
}

type BubbleUI struct{}

func (BubbleUI) Run(connections []string, preselected string, sqls map[string]config.Sqls) (string, string, bool, error) {
	model := tui.NewModel(connections, preselected, sqls)
	program := tea.NewProgram(model)

	finalModel, err := program.Run()
	if err != nil {
		return "", "", false, err
	}

	final, ok := finalModel.(tui.Model)
	if !ok {
		return "", "", false, errors.New("unexpected model type")
	}

	if final.State == tui.StateCancelled {
		return "", "", true, final.Err
	}

	return final.SelectedConn, final.SQL, false, nil
}

func DefaultConfigPath(home string) (string, error) {
	if home == "" {
		var err error
		home, err = os.UserHomeDir()
		if err != nil {
			return "", err
		}
	}

	return filepath.Join(home, ".config", "sqlmagic", "config.toml"), nil
}

func DefaultHistoryPath(home string) (string, error) {
	if home == "" {
		var err error
		home, err = os.UserHomeDir()
		if err != nil {
			return "", err
		}
	}

	return filepath.Join(home, ".config", "sqlmagic", "history"), nil
}

func withDefaults(deps Deps) Deps {
	if deps.LoadConfig == nil {
		deps.LoadConfig = config.LoadConfig
	}
	if deps.ResolveConnection == nil {
		deps.ResolveConnection = connections.ResolveConnection
	}
	if deps.ConnectionNames == nil {
		deps.ConnectionNames = connections.ConnectionNames
	}
	if deps.UI == nil {
		deps.UI = BubbleUI{}
	}
	if deps.RunQuery == nil {
		deps.RunQuery = query.RunQuery
	}
	if deps.PipeToCsvlens == nil {
		deps.PipeToCsvlens = func(reader io.Reader) error {
			return runner.PipeToCsvlens(reader, nil)
		}
	}
	if deps.AppendHistory == nil {
		deps.AppendHistory = history.Append
	}

	return deps
}
