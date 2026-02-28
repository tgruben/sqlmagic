package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

type Config struct {
	DefaultConnection string                `toml:"default_connection"`
	Connections       map[string]Connection `toml:"connections"`
}

type Connection struct {
	Type string `toml:"type"`
	DSN  string `toml:"dsn"`
	Path string `toml:"path"`
	Sqls *Sqls  `toml:"sqls"`
}

type Sqls struct {
	Driver         string `toml:"driver"`
	DataSourceName string `toml:"data_source_name"`
	Command        string `toml:"command"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return nil, err
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	if len(c.Connections) == 0 {
		return errors.New("no connections configured")
	}

	if c.DefaultConnection != "" {
		if _, ok := c.Connections[c.DefaultConnection]; !ok {
			return fmt.Errorf("default connection %q not found", c.DefaultConnection)
		}
	}

	for name, conn := range c.Connections {
		switch conn.Type {
		case "postgres":
			if conn.DSN == "" {
				return fmt.Errorf("connection %q missing dsn", name)
			}
		case "sqlite", "duckdb":
			if conn.Path == "" {
				return fmt.Errorf("connection %q missing path", name)
			}
		default:
			return fmt.Errorf("connection %q has unknown type %q", name, conn.Type)
		}

		if conn.Sqls != nil {
			if conn.Sqls.Driver == "" {
				return fmt.Errorf("connection %q sqls missing driver", name)
			}
			if conn.Sqls.DataSourceName == "" {
				return fmt.Errorf("connection %q sqls missing data_source_name", name)
			}
		}
	}

	return nil
}
