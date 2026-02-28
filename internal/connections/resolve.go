package connections

import (
	"fmt"
	"sort"

	"sqlmagic/internal/config"
)

func ResolveConnection(cfg *config.Config, requested string) (string, config.Connection, bool, error) {
	if cfg == nil {
		return "", config.Connection{}, false, fmt.Errorf("config is nil")
	}

	if requested != "" {
		conn, ok := cfg.Connections[requested]
		if !ok {
			return "", config.Connection{}, false, fmt.Errorf("connection %q not found", requested)
		}
		return requested, conn, false, nil
	}

	if cfg.DefaultConnection != "" {
		return cfg.DefaultConnection, cfg.Connections[cfg.DefaultConnection], false, nil
	}

	if len(cfg.Connections) == 1 {
		for name, conn := range cfg.Connections {
			return name, conn, false, nil
		}
	}

	return "", config.Connection{}, true, nil
}

func ConnectionNames(cfg *config.Config) []string {
	if cfg == nil {
		return nil
	}

	names := make([]string, 0, len(cfg.Connections))
	for name := range cfg.Connections {
		names = append(names, name)
	}

	sort.Strings(names)
	return names
}
