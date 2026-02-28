package runner

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type fakeRunner struct {
	name   string
	args   []string
	stdin  string
	errOut error
}

func (f *fakeRunner) Run(name string, args []string, stdin io.Reader) error {
	f.name = name
	f.args = append([]string(nil), args...)
	if stdin != nil {
		data, _ := io.ReadAll(stdin)
		f.stdin = string(data)
	}
	return f.errOut
}

func TestPipeToCsvlensInvokesRunner(t *testing.T) {
	fake := &fakeRunner{}

	if err := PipeToCsvlens(strings.NewReader("a"), fake); err != nil {
		t.Fatalf("PipeToCsvlens: %v", err)
	}
	if fake.name != "csvlens" {
		t.Fatalf("expected csvlens, got %q", fake.name)
	}
	if len(fake.args) != 0 {
		t.Fatalf("expected no args, got %v", fake.args)
	}
	if fake.stdin != "a" {
		t.Fatalf("expected stdin 'a', got %q", fake.stdin)
	}
}

func TestPipeToCsvlensMissing(t *testing.T) {
	fake := &fakeRunner{errOut: ErrNotFound}

	err := PipeToCsvlens(strings.NewReader("a"), fake)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "csvlens not found") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPipeToCsvlensOtherError(t *testing.T) {
	boom := errors.New("boom")
	fake := &fakeRunner{errOut: boom}

	err := PipeToCsvlens(strings.NewReader("a"), fake)
	if !errors.Is(err, boom) {
		t.Fatalf("expected boom error, got %v", err)
	}
}
