package connections

import (
	"testing"

	"sqlmagic/internal/config"
)

func TestResolveRequestedConnection(t *testing.T) {
	cfg := &config.Config{
		Connections: map[string]config.Connection{
			"prod":  {Type: "postgres", DSN: "postgres://user:pass@localhost/db"},
			"local": {Type: "sqlite", Path: "/tmp/test.db"},
		},
	}

	name, conn, needsPicker, err := ResolveConnection(cfg, "local")
	if err != nil {
		t.Fatalf("ResolveConnection: %v", err)
	}
	if needsPicker {
		t.Fatal("expected no picker")
	}
	if name != "local" {
		t.Fatalf("expected local, got %q", name)
	}
	if conn.Type != "sqlite" {
		t.Fatalf("expected sqlite, got %q", conn.Type)
	}
}

func TestResolveDefaultConnection(t *testing.T) {
	cfg := &config.Config{
		DefaultConnection: "prod",
		Connections: map[string]config.Connection{
			"prod": {Type: "postgres", DSN: "postgres://user:pass@localhost/db"},
		},
	}

	name, _, needsPicker, err := ResolveConnection(cfg, "")
	if err != nil {
		t.Fatalf("ResolveConnection: %v", err)
	}
	if needsPicker {
		t.Fatal("expected no picker")
	}
	if name != "prod" {
		t.Fatalf("expected prod, got %q", name)
	}
}

func TestResolveSingleConnectionNoDefault(t *testing.T) {
	cfg := &config.Config{
		Connections: map[string]config.Connection{
			"only": {Type: "sqlite", Path: "/tmp/test.db"},
		},
	}

	name, _, needsPicker, err := ResolveConnection(cfg, "")
	if err != nil {
		t.Fatalf("ResolveConnection: %v", err)
	}
	if needsPicker {
		t.Fatal("expected no picker")
	}
	if name != "only" {
		t.Fatalf("expected only, got %q", name)
	}
}

func TestResolveNeedsPicker(t *testing.T) {
	cfg := &config.Config{
		Connections: map[string]config.Connection{
			"prod":  {Type: "postgres", DSN: "postgres://user:pass@localhost/db"},
			"local": {Type: "sqlite", Path: "/tmp/test.db"},
		},
	}

	_, _, needsPicker, err := ResolveConnection(cfg, "")
	if err != nil {
		t.Fatalf("ResolveConnection: %v", err)
	}
	if !needsPicker {
		t.Fatal("expected picker")
	}
}

func TestResolveUnknownRequested(t *testing.T) {
	cfg := &config.Config{
		Connections: map[string]config.Connection{
			"prod": {Type: "postgres", DSN: "postgres://user:pass@localhost/db"},
		},
	}

	if _, _, _, err := ResolveConnection(cfg, "missing"); err == nil {
		t.Fatal("expected error for missing connection")
	}
}
