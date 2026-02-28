# sqlmagic

Terminal SQL runner with a centered TUI editor, `csvlens` output, and optional `sqls` LSP completions.

## Install

Prereqs:
- `csvlens` on PATH
- `sqls` on PATH for completions/diagnostics (optional)

```bash
go build -o sqlmagic ./cmd/sqlmagic
```

DuckDB requires cgo and the DuckDB library:

```bash
go build -tags duckdb -o sqlmagic ./cmd/sqlmagic
```

## Config

Default config path: `~/.config/sqlmagic/config.toml`

Example:

```toml

default_connection = "local"

[connections.local]
type = "sqlite"
path = "/tmp/test.db"

[connections.prod]
type = "postgres"
dsn = "postgres://user:pass@localhost/db?sslmode=disable"
  [connections.prod.sqls]
  driver = "postgresql"
  data_source_name = "postgres://user:pass@localhost/db?sslmode=disable"

[connections.duck]
type = "duckdb"
path = "/tmp/test.duckdb"
  [connections.duck.sqls]
  driver = "duckdb"
  data_source_name = "/tmp/test.duckdb"
```

## Usage

```bash
sqlmagic
```

Options:

```bash
sqlmagic --config /path/to/config.toml --conn prod
```

Keybindings:
- `Ctrl+Enter`: run
- `Esc`: cancel
- `Ctrl+Space`: show completions (requires sqls config)
 - `Ctrl+S`: run (alternate)

## Notes

- SELECT queries stream CSV to `csvlens`.
- Non-SELECT queries print a summary (rows affected).
- Query history is stored in `~/.config/sqlmagic/history`.
- LSP support uses `sqls` and is configured per connection.

## License

MIT. See `LICENSE`.
