package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"fmt"
	"strings"
)

// ColumnKind is the SQL type and role of a generated column.
type ColumnKind string

const (
	IDColumn        ColumnKind = "id"
	TextColumn      ColumnKind = "text"
	LongTextColumn  ColumnKind = "long-text"
	IntegerColumn   ColumnKind = "integer"
	FloatColumn     ColumnKind = "float"
	BoolColumn      ColumnKind = "bool"
	ReferenceColumn ColumnKind = "reference"
)

// Column is one generated column.
type Column struct {
	// Name is the column name in snake_case.
	Name string
	// Kind is the SQL type and role.
	Kind ColumnKind
	// NotNull adds NOT NULL.
	NotNull bool
	// Unique adds UNIQUE.
	Unique bool
	// Target is the referenced table for ReferenceColumn.
	Target string
	// Cascade adds ON DELETE CASCADE to a ReferenceColumn.
	Cascade bool
}

// ChildKind is the shape of a child table.
type ChildKind string

const (
	// ChildStrings is a list of strings: rowid, owner_rowid, position, value.
	ChildStrings ChildKind = "strings"
	// ChildJoin is a list of references: rowid, owner_rowid, position, target_rowid.
	ChildJoin ChildKind = "join"
	// ChildStruct is a single struct value: rowid, owner_rowid, its columns.
	ChildStruct ChildKind = "struct"
	// ChildStructs is a list of struct values: rowid, owner_rowid, position, its
	// columns.
	ChildStructs ChildKind = "structs"
)

// Child is one child table of an entity or struct.
type Child struct {
	// Name is the field name in snake_case.
	Name string
	// Kind is the child table shape.
	Kind ChildKind
	// Target is the referenced table for ChildJoin.
	Target string
	// Columns are the struct's columns for ChildStruct.
	Columns []Column
	// Children are the struct's own child tables for ChildStruct.
	Children []Child
}

// createEntityTables creates an entity table and its child tables.
func createEntityTables(ctx context.Context, q Querier, d Dialect, table string, columns []Column, children []Child) error {
	definitions, err := columnDefinitions(d, columns)

	if err != nil {
		return err
	}

	internalKey, err := d.internalKeyDDL()

	if err != nil {
		return err
	}

	idType, err := d.IDType()

	if err != nil {
		return err
	}

	quotedTable, err := d.Quote(table)

	if err != nil {
		return err
	}

	all := append([]string{internalKey, fmt.Sprintf(`"id" %s UNIQUE NOT NULL`, idType)}, definitions...)

	statement := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (%s)`, quotedTable, strings.Join(all, ", "))

	if _, err := q.ExecContext(ctx, statement); err != nil {
		return fmt.Errorf("creating %s: %w", table, err)
	}

	for _, child := range children {
		if err := createChildTable(ctx, q, d, table, child); err != nil {
			return err
		}
	}

	return nil
}

// createChildTable creates a child table of an entity or struct table.
func createChildTable(ctx context.Context, q Querier, d Dialect, ownerTable string, child Child) error {
	name := ownerTable + "__" + child.Name

	quotedName, err := d.Quote(name)

	if err != nil {
		return err
	}

	internalKey, err := d.internalKeyDDL()

	if err != nil {
		return err
	}

	ownerKey, err := d.ownerKeyDDL(ownerTable)

	if err != nil {
		return err
	}

	integerType, err := d.IntegerType()

	if err != nil {
		return err
	}

	switch child.Kind {
	case ChildStrings:
		valueType, err := d.TextType(0)

		if err != nil {
			return err
		}

		statement := fmt.Sprintf(
			`CREATE TABLE IF NOT EXISTS %s (%s, %s, "position" %s NOT NULL, "value" %s NOT NULL, UNIQUE ("owner_rowid", "position"))`,
			quotedName, internalKey, ownerKey, integerType, valueType,
		)

		if _, err := q.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("creating %s: %w", name, err)
		}

		return nil
	case ChildJoin:
		targetKey, err := d.targetKeyDDL(child.Target)

		if err != nil {
			return err
		}

		statement := fmt.Sprintf(
			`CREATE TABLE IF NOT EXISTS %s (%s, %s, "position" %s NOT NULL, %s, UNIQUE ("owner_rowid", "position"))`,
			quotedName, internalKey, ownerKey, integerType, targetKey,
		)

		if _, err := q.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("creating %s: %w", name, err)
		}

		return nil
	case ChildStruct:
		definitions, err := columnDefinitions(d, child.Columns)

		if err != nil {
			return err
		}

		parts := []string{internalKey, ownerKey}
		parts = append(parts, definitions...)
		parts = append(parts, `UNIQUE ("owner_rowid")`)

		statement := fmt.Sprintf(
			`CREATE TABLE IF NOT EXISTS %s (%s)`,
			quotedName, strings.Join(parts, ", "),
		)

		if _, err := q.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("creating %s: %w", name, err)
		}

		for _, nested := range child.Children {
			if err := createChildTable(ctx, q, d, name, nested); err != nil {
				return err
			}
		}

		return nil
	case ChildStructs:
		definitions, err := columnDefinitions(d, child.Columns)

		if err != nil {
			return err
		}

		parts := []string{internalKey, ownerKey, fmt.Sprintf(`"position" %s NOT NULL`, integerType)}
		parts = append(parts, definitions...)
		parts = append(parts, `UNIQUE ("owner_rowid", "position")`)

		statement := fmt.Sprintf(
			`CREATE TABLE IF NOT EXISTS %s (%s)`,
			quotedName, strings.Join(parts, ", "),
		)

		if _, err := q.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("creating %s: %w", name, err)
		}

		return nil
	default:
		return fmt.Errorf("%s: unknown child kind %q", name, child.Kind)
	}
}

// columnDefinitions renders the SQL definitions of columns.
func columnDefinitions(d Dialect, columns []Column) ([]string, error) {
	definitions := make([]string, len(columns))

	for i, column := range columns {
		quoted, err := d.Quote(column.Name)

		if err != nil {
			return nil, err
		}

		var columnType string

		switch column.Kind {
		case TextColumn:
			columnType, err = d.TextType(0)
		case LongTextColumn:
			columnType, err = d.LongTextType()
		case IntegerColumn:
			columnType, err = d.IntegerType()
		case FloatColumn:
			columnType, err = d.FloatType()
		case BoolColumn:
			columnType, err = d.BoolType()
		case IDColumn:
			columnType, err = d.IDType()
		case ReferenceColumn:
			columnType, err = d.IntegerType()

			if err == nil {
				target, quoteErr := d.Quote(column.Target)

				if quoteErr != nil {
					return nil, quoteErr
				}

				columnType = fmt.Sprintf(`%s REFERENCES %s ("rowid")`, columnType, target)

				if column.Cascade {
					columnType += " ON DELETE CASCADE"
				}
			}
		default:
			err = fmt.Errorf("unknown column kind %q", column.Kind)
		}

		if err != nil {
			return nil, err
		}

		definition := fmt.Sprintf("%s %s", quoted, columnType)

		if column.NotNull {
			definition += " NOT NULL"
		}

		if column.Unique {
			definition += " UNIQUE"
		}

		definitions[i] = definition
	}

	return definitions, nil
}
