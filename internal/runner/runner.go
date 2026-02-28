package runner

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
)

var ErrNotFound = errors.New("command not found")

type ExecRunner interface {
	Run(name string, args []string, stdin io.Reader) error
}

type defaultRunner struct{}

func (d defaultRunner) Run(name string, args []string, stdin io.Reader) error {
	path, err := exec.LookPath(name)
	if err != nil {
		return ErrNotFound
	}

	cmd := exec.Command(path, args...)
	cmd.Stdin = stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func PipeToCsvlens(reader io.Reader, runner ExecRunner) error {
	if runner == nil {
		runner = defaultRunner{}
	}

	if err := runner.Run("csvlens", nil, reader); err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("csvlens not found: install csvlens and ensure it is on PATH")
		}
		return err
	}

	return nil
}
