// Package database holds the dialect-specific SQL that reads and writes the
// canonical models. It works on models, not DTOs; the repository package is the
// client-facing layer above it.
//
// Source of truth: docs/global-notes/sql.md, docs/adr/0003-repository-over-models.md
package database

import (
	"fmt"
	"strings"
)

// Dialect is a relational database this package can write SQL for.
type Dialect string

const (
	SQLite     Dialect = "sqlite"
	PostgreSQL Dialect = "postgresql"
	MySQL      Dialect = "mysql"
)

// ErrInvalidDialect is returned for a Dialect that has no SQL in this package.
var ErrInvalidDialect = fmt.Errorf("invalid database dialect")

// DriverName returns the database/sql driver name for this dialect.
func (this Dialect) DriverName() (string, error) {
	switch this {
	case SQLite:
		return "sqlite", nil
	case PostgreSQL:
		return "pgx", nil
	case MySQL:
		return "mysql", nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidDialect, string(this))
	}
}

// Placeholder returns the parameter marker for the 1-based position n.
func (this Dialect) Placeholder(n int) (string, error) {
	switch this {
	case SQLite, MySQL:
		return "?", nil
	case PostgreSQL:
		return fmt.Sprintf("$%d", n), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidDialect, string(this))
	}
}

// Quote surrounds a table or column name with the dialect's quote character.
func (this Dialect) Quote(name string) (string, error) {
	var quote string

	switch this {
	case SQLite, PostgreSQL:
		quote = `"`
	case MySQL:
		quote = "`"
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidDialect, string(this))
	}

	escaped := strings.ReplaceAll(name, quote, quote+quote)

	return quote + escaped + quote, nil
}

// QuoteAll quotes every name in order.
func (this Dialect) QuoteAll(names ...string) ([]string, error) {
	quoted := make([]string, len(names))

	for i, name := range names {
		q, err := this.Quote(name)

		if err != nil {
			return nil, err
		}

		quoted[i] = q
	}

	return quoted, nil
}

// column types

// IDType is the column type for an id.ID.
func (this Dialect) IDType() (string, error) {
	switch this {
	case SQLite:
		return "TEXT", nil
	case PostgreSQL:
		return "UUID", nil
	case MySQL:
		return "CHAR(36)", nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidDialect, string(this))
	}
}

// TextType is the column type for a string of at most maxLength characters;
// maxLength <= 0 means no declared maximum.
func (this Dialect) TextType(maxLength int) (string, error) {
	switch this {
	case SQLite, PostgreSQL:
		return "TEXT", nil
	case MySQL:
		if maxLength > 0 {
			return fmt.Sprintf("VARCHAR(%d)", maxLength), nil
		}

		return "VARCHAR(255)", nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidDialect, string(this))
	}
}

// FloatType is the column type for a float.
func (this Dialect) FloatType() (string, error) {
	switch this {
	case SQLite:
		return "REAL", nil
	case PostgreSQL:
		return "DOUBLE PRECISION", nil
	case MySQL:
		return "DOUBLE", nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidDialect, string(this))
	}
}

// BoolType is the column type for a bool.
func (this Dialect) BoolType() (string, error) {
	switch this {
	case SQLite:
		return "INTEGER", nil
	case PostgreSQL, MySQL:
		return "BOOLEAN", nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidDialect, string(this))
	}
}

// LongTextType is the column type for free text with no declared maximum. It is
// never a bounded VARCHAR, because a definition or description can exceed any
// small limit.
func (this Dialect) LongTextType() (string, error) {
	switch this {
	case SQLite, PostgreSQL, MySQL:
		return "TEXT", nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidDialect, string(this))
	}
}

// IntegerType is the column type for an integer.
func (this Dialect) IntegerType() (string, error) {
	switch this {
	case SQLite:
		return "INTEGER", nil
	case PostgreSQL, MySQL:
		return "BIGINT", nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidDialect, string(this))
	}
}

// internalKeyDDL returns the primary-key definition for an internal key.
func (this Dialect) internalKeyDDL() (string, error) {
	switch this {
	case SQLite:
		return `"rowid" INTEGER PRIMARY KEY`, nil
	case PostgreSQL:
		return `"rowid" BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY`, nil
	case MySQL:
		return "`rowid` BIGINT AUTO_INCREMENT PRIMARY KEY", nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidDialect, string(this))
	}
}

// ownerKeyDDL returns the column definition for an owner_rowid foreign key.
func (this Dialect) ownerKeyDDL(ownerTable string) (string, error) {
	owner, err := this.Quote(ownerTable)

	if err != nil {
		return "", err
	}

	integer, err := this.IntegerType()

	if err != nil {
		return "", err
	}

	return fmt.Sprintf(`"owner_rowid" %s NOT NULL REFERENCES %s ("rowid") ON DELETE CASCADE`, integer, owner), nil
}

// targetKeyDDL returns the column definition for a target_rowid foreign key.
func (this Dialect) targetKeyDDL(targetTable string) (string, error) {
	target, err := this.Quote(targetTable)

	if err != nil {
		return "", err
	}

	integer, err := this.IntegerType()

	if err != nil {
		return "", err
	}

	return fmt.Sprintf(`"target_rowid" %s NOT NULL REFERENCES %s ("rowid")`, integer, target), nil
}

// upsertClause returns the tail of an insert that updates the given columns on
// a primary-key or unique-id conflict.
func (this Dialect) upsertClause(columns ...string) (string, error) {
	quoted, err := this.QuoteAll(columns...)

	if err != nil {
		return "", err
	}

	switch this {
	case SQLite:
		return fmt.Sprintf(` ON CONFLICT ("id") DO UPDATE SET %s`, this.assignments("excluded", quoted)), nil
	case PostgreSQL:
		return fmt.Sprintf(` ON CONFLICT ("id") DO UPDATE SET %s`, this.assignments("EXCLUDED", quoted)), nil
	case MySQL:
		parts := make([]string, len(quoted))

		for i, column := range quoted {
			parts[i] = fmt.Sprintf("%s = VALUES(%s)", column, column)
		}

		return " ON DUPLICATE KEY UPDATE " + strings.Join(parts, ", "), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidDialect, string(this))
	}
}

func (this Dialect) assignments(prefix string, columns []string) string {
	parts := make([]string, len(columns))

	for i, column := range columns {
		parts[i] = fmt.Sprintf("%s = %s.%s", column, prefix, column)
	}

	return strings.Join(parts, ", ")
}
