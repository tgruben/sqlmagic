package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	return path
}

func TestLoadConfigValid(t *testing.T) {
	path := writeTempConfig(t, `default_connection = "prod"

[connections.prod]
type = "postgres"
dsn = "postgres://user:pass@localhost/db?sslmode=disable"

[connections.local]
type = "sqlite"
path = "/tmp/test.db"
`)

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}

	if cfg.DefaultConnection != "prod" {
		t.Fatalf("expected default connection prod, got %q", cfg.DefaultConnection)
	}

	if len(cfg.Connections) != 2 {
		t.Fatalf("expected 2 connections, got %d", len(cfg.Connections))
	}
}

func TestValidateUnknownType(t *testing.T) {
	cfg := &Config{
		Connections: map[string]Connection{
			"bad": {Type: "mysql", DSN: "ignored"},
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for unknown type")
	}
}

func TestValidateMissingPostgresDSN(t *testing.T) {
	cfg := &Config{
		Connections: map[string]Connection{
			"prod": {Type: "postgres"},
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for missing dsn")
	}
}

func TestValidateMissingPath(t *testing.T) {
	cfg := &Config{
		Connections: map[string]Connection{
			"local": {Type: "sqlite"},
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for missing path")
	}
}

func TestValidateDefaultMissing(t *testing.T) {
	cfg := &Config{
		DefaultConnection: "missing",
		Connections: map[string]Connection{
			"prod": {Type: "postgres", DSN: "postgres://user:pass@localhost/db"},
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for missing default connection")
	}
}

func TestValidateSqlsConfig(t *testing.T) {
	cfg := &Config{
		Connections: map[string]Connection{
			"prod": {
				Type: "postgres",
				DSN:  "postgres://user:pass@localhost/db",
				Sqls: &Sqls{
					Driver:         "postgresql",
					DataSourceName: "postgres://user:pass@localhost/db",
				},
			},
		},
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got %v", err)
	}
}

func TestValidateSqlsMissingFields(t *testing.T) {
	cfg := &Config{
		Connections: map[string]Connection{
			"prod": {
				Type: "postgres",
				DSN:  "postgres://user:pass@localhost/db",
				Sqls: &Sqls{},
			},
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for missing sqls fields")
	}
}
