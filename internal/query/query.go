package query

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/csv"
	"fmt"
	"io"
	"time"
	"unicode/utf8"

	"sqlmagic/internal/config"
)

type ResultType int

const (
	ResultRows ResultType = iota
	ResultSummary
)

type Summary struct {
	RowsAffected int64
	Elapsed      time.Duration
}

type Result struct {
	Type    ResultType
	CSV     io.Reader
	Summary Summary
}

func RunQuery(ctx context.Context, conn config.Connection, query string) (Result, error) {
	db, err := openDB(conn)
	if err != nil {
		return Result{}, err
	}
	defer db.Close()

	start := time.Now()
	rows, err := db.QueryContext(ctx, query)
	if err == nil {
		columns, err := rows.Columns()
		if err != nil {
			rows.Close()
			return Result{}, err
		}
		if len(columns) > 0 {
			return Result{
				Type: ResultRows,
				CSV:  rowsToCSV(rows, columns),
			}, nil
		}
		rows.Close()
	}

	result, err := db.ExecContext(ctx, query)
	if err != nil {
		return Result{}, err
	}

	affected, _ := result.RowsAffected()
	return Result{
		Type: ResultSummary,
		Summary: Summary{
			RowsAffected: affected,
			Elapsed:      time.Since(start),
		},
	}, nil
}

func openDB(conn config.Connection) (*sql.DB, error) {
	switch conn.Type {
	case "postgres":
		return sql.Open("pgx", conn.DSN)
	case "sqlite":
		return sql.Open("sqlite", conn.Path)
	case "duckdb":
		if !duckdbAvailable {
			return nil, fmt.Errorf("duckdb driver not available (build with -tags duckdb)")
		}
		return sql.Open("duckdb", conn.Path)
	default:
		return nil, fmt.Errorf("unknown connection type %q", conn.Type)
	}
}

func rowsToCSV(rows *sql.Rows, columns []string) io.Reader {
	pr, pw := io.Pipe()

	go func() {
		defer rows.Close()
		writer := csv.NewWriter(pw)

		if err := writer.Write(columns); err != nil {
			pw.CloseWithError(err)
			return
		}

		values := make([]any, len(columns))
		valuePtrs := make([]any, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		for rows.Next() {
			if err := rows.Scan(valuePtrs...); err != nil {
				pw.CloseWithError(err)
				return
			}
			record := make([]string, len(columns))
			for i, value := range values {
				record[i] = formatValue(value)
			}
			if err := writer.Write(record); err != nil {
				pw.CloseWithError(err)
				return
			}
		}

		if err := rows.Err(); err != nil {
			pw.CloseWithError(err)
			return
		}

		writer.Flush()
		if err := writer.Error(); err != nil {
			pw.CloseWithError(err)
			return
		}

		pw.Close()
	}()

	return pr
}

func formatValue(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case []byte:
		if utf8.Valid(v) {
			return string(v)
		}
		return base64.StdEncoding.EncodeToString(v)
	case time.Time:
		return v.Format(time.RFC3339Nano)
	case string:
		if utf8.ValidString(v) {
			return v
		}
		return base64.StdEncoding.EncodeToString([]byte(v))
	default:
		return fmt.Sprint(v)
	}
}
