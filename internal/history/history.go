package history

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const maxScanTokenSize = 1024 * 1024

func Append(path string, query string) error {
	if path == "" {
		return errors.New("history path is empty")
	}

	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer file.Close()

	encoded, err := json.Marshal(query)
	if err != nil {
		return err
	}

	if _, err := file.Write(append(encoded, '\n')); err != nil {
		return err
	}

	return nil
}

func Load(path string, limit int) ([]string, error) {
	if path == "" {
		return nil, errors.New("history path is empty")
	}

	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), maxScanTokenSize)

	items := make([]string, 0)
	for scanner.Scan() {
		var query string
		if err := json.Unmarshal(scanner.Bytes(), &query); err != nil {
			return nil, err
		}
		items = append(items, query)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if limit > 0 && len(items) > limit {
		items = items[len(items)-limit:]
	}

	return items, nil
}
