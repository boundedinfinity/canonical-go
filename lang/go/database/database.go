package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// ErrNotFound is returned when a row does not exist. The repository package
// wraps it in its own sentinel for clients.
var ErrNotFound = errors.New("row not found")

// Querier is the subset of *sql.DB and *sql.Tx this package uses.
type Querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Open opens a database for the dialect, verifying the connection. For SQLite it
// appends the pragma that turns foreign keys on, since they default to off.
func Open(dialect Dialect, dsn string) (*sql.DB, error) {
	driver, err := dialect.DriverName()

	if err != nil {
		return nil, err
	}

	if dialect == SQLite {
		dsn = withSQLiteForeignKeys(dsn)
	}

	db, err := sql.Open(driver, dsn)

	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("opening %s: %w", dialect, err)
	}

	return db, nil
}

func withSQLiteForeignKeys(dsn string) string {
	if strings.Contains(dsn, "_pragma=foreign_keys") {
		return dsn
	}

	switch {
	case strings.Contains(dsn, "?"):
		return dsn + "&_pragma=foreign_keys(1)"
	case dsn == ":memory:":
		return "file::memory:?_pragma=foreign_keys(1)"
	default:
		return dsn + "?_pragma=foreign_keys(1)"
	}
}

// exists reports whether a table exists, using the dialect's catalog.
func exists(ctx context.Context, q Querier, dialect Dialect, table string) (bool, error) {
	var query string

	switch dialect {
	case SQLite:
		query = `SELECT 1 FROM "sqlite_master" WHERE "type" = 'table' AND "name" = ? LIMIT 1`
	case PostgreSQL:
		query = `SELECT 1 FROM "pg_catalog"."pg_class" WHERE "relkind" = 'r' AND "relname" = $1 LIMIT 1`
	case MySQL:
		query = "SELECT 1 FROM `information_schema`.`tables` WHERE `table_schema` = DATABASE() AND `table_name` = ? LIMIT 1"
	default:
		return false, fmt.Errorf("%w: %q", ErrInvalidDialect, string(dialect))
	}

	var found int

	if err := q.QueryRowContext(ctx, query, table).Scan(&found); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}

		return false, err
	}

	return true, nil
}

// TableExists reports whether the table exists.
func TableExists(ctx context.Context, q Querier, dialect Dialect, table string) (bool, error) {
	return exists(ctx, q, dialect, table)
}

// requireId rejects the Nil UUID, which means "not assigned yet".
func requireId(value id.ID, what string) error {
	if value.IsZero() {
		return fmt.Errorf("%s: %w", what, id.ErrInvalid)
	}

	if err := value.Validate(); err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}

	return nil
}
