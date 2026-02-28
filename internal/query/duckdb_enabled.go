//go:build duckdb

package query

import _ "github.com/marcboeker/go-duckdb"

func init() {
	duckdbAvailable = true
}
