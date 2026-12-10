// Package dbtest provides databases for the database and repository tests.
//
// Source of truth: docs/global-notes/sql.md (Tests)
package dbtest

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"

	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/canonical-go/lang/go/repository"
)

// Dialects returns SQLite, plus PostgreSQL and MySQL when their DSN
// environment variables are set.
func Dialects(t *testing.T) []database.Dialect {
	t.Helper()

	dialects := []database.Dialect{database.SQLite}

	if os.Getenv("CANONICAL_POSTGRES_DSN") != "" {
		dialects = append(dialects, database.PostgreSQL)
	}

	if os.Getenv("CANONICAL_MYSQL_DSN") != "" {
		dialects = append(dialects, database.MySQL)
	}

	return dialects
}

// Open returns a database for the dialect. SQLite gets a fresh file database
// per test; PostgreSQL and MySQL use their DSN environment variables.
func Open(t *testing.T, dialect database.Dialect) *sql.DB {
	t.Helper()

	var dsn string

	switch dialect {
	case database.SQLite:
		path := filepath.Join(t.TempDir(), "canonical.db")
		dsn = "file:" + path
	case database.PostgreSQL:
		dsn = os.Getenv("CANONICAL_POSTGRES_DSN")

		if dsn == "" {
			t.Skip("CANONICAL_POSTGRES_DSN is not set")
		}
	case database.MySQL:
		dsn = os.Getenv("CANONICAL_MYSQL_DSN")

		if dsn == "" {
			t.Skip("CANONICAL_MYSQL_DSN is not set")
		}
	default:
		t.Fatalf("unknown dialect %q", dialect)
	}

	db, err := database.Open(dialect, dsn)

	if err != nil {
		t.Fatalf("opening %s: %v", dialect, err)
	}

	t.Cleanup(func() { db.Close() })

	return db
}

// Repository returns a repository on a fresh database for the dialect, with the
// model tables created.
func Repository(t *testing.T, dialect database.Dialect) *repository.Repository {
	t.Helper()

	db := Open(t, dialect)

	repo, err := repository.New(db, dialect)

	if err != nil {
		t.Fatalf("repository.New(%s): %v", dialect, err)
	}

	if err := repo.Init(context.Background()); err != nil {
		t.Fatalf("Init(%s): %v", dialect, err)
	}

	return repo
}

// DropLabelTables removes the label tables. It is used only by tests that need
// a clean database they did not create.
func DropLabelTables(ctx context.Context, db *sql.DB, dialect database.Dialect) error {
	quoted := func(name string) string {
		q, _ := dialect.Quote(name)
		return q
	}

	for _, table := range []string{"label_group__labels", "label_group__acronyms", "label_group", "label__acronyms", "label"} {
		if _, err := db.ExecContext(ctx, fmt.Sprintf("DROP TABLE IF EXISTS %s", quoted(table))); err != nil {
			return err
		}
	}

	return nil
}
