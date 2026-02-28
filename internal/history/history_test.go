package history

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAppendAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history")

	if err := Append(path, "select 1"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := Append(path, "select 2"); err != nil {
		t.Fatalf("Append: %v", err)
	}

	items, err := Load(path, 10)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[1] != "select 2" {
		t.Fatalf("expected last item select 2, got %q", items[1])
	}
}

func TestLoadLimit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history")

	if err := Append(path, "one"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := Append(path, "two"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := Append(path, "three"); err != nil {
		t.Fatalf("Append: %v", err)
	}

	items, err := Load(path, 2)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0] != "two" || items[1] != "three" {
		t.Fatalf("unexpected items: %v", items)
	}
}

func TestLoadMissingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history")

	items, err := Load(path, 10)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected empty items, got %d", len(items))
	}
}

func TestAppendCreatesDir(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "history")

	if err := Append(path, "select 1"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected file to exist: %v", err)
	}
}
