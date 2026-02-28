package query

import (
	"context"
	"database/sql"
	"io"
	"path/filepath"
	"testing"

	"sqlmagic/internal/config"
)

func setupSQLiteDB(t *testing.T) config.Connection {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(`create table items (id integer, name text);
insert into items (id, name) values (1, 'a'), (2, 'b');`); err != nil {
		t.Fatalf("seed sqlite: %v", err)
	}

	return config.Connection{Type: "sqlite", Path: path}
}

func TestRunQuerySelect(t *testing.T) {
	conn := setupSQLiteDB(t)

	res, err := RunQuery(context.Background(), conn, "select id, name from items order by id")
	if err != nil {
		t.Fatalf("RunQuery: %v", err)
	}
	if res.Type != ResultRows {
		t.Fatalf("expected ResultRows, got %v", res.Type)
	}

	data, err := io.ReadAll(res.CSV)
	if err != nil {
		t.Fatalf("read csv: %v", err)
	}

	expected := "id,name\n1,a\n2,b\n"
	if string(data) != expected {
		t.Fatalf("unexpected csv:\n%s", string(data))
	}
}

func TestRunQueryEmptySelect(t *testing.T) {
	conn := setupSQLiteDB(t)

	res, err := RunQuery(context.Background(), conn, "select id from items where id = 99")
	if err != nil {
		t.Fatalf("RunQuery: %v", err)
	}
	if res.Type != ResultRows {
		t.Fatalf("expected ResultRows, got %v", res.Type)
	}

	data, err := io.ReadAll(res.CSV)
	if err != nil {
		t.Fatalf("read csv: %v", err)
	}

	expected := "id\n"
	if string(data) != expected {
		t.Fatalf("unexpected csv:\n%s", string(data))
	}
}

func TestRunQueryNonSelect(t *testing.T) {
	conn := setupSQLiteDB(t)

	res, err := RunQuery(context.Background(), conn, "update items set name = 'z' where id = 1")
	if err != nil {
		t.Fatalf("RunQuery: %v", err)
	}
	if res.Type != ResultSummary {
		t.Fatalf("expected ResultSummary, got %v", res.Type)
	}
	if res.Summary.RowsAffected != 1 {
		t.Fatalf("expected 1 row affected, got %d", res.Summary.RowsAffected)
	}
}
