package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// StringFilter is a string predicate. Every field is optional; an all-empty
// filter matches any value.
type StringFilter struct {
	Equals    optioner.Option[string]
	NotEquals optioner.Option[string]
	Contains  optioner.Option[string]
}

// LabelFilter selects Label rows. An all-empty filter matches every row.
type LabelFilter struct {
	Name        StringFilter
	Acronym     StringFilter
	Description StringFilter
}

// CreateLabelTables creates the tables holding Label rows and their acronyms.
func CreateLabelTables(ctx context.Context, q Querier, d Dialect) error {
	table := "label"
	child := "label__acronyms"

	quotedTable, err := d.Quote(table)

	if err != nil {
		return err
	}

	quotedChild, err := d.Quote(child)

	if err != nil {
		return err
	}

	internalKey, err := d.internalKeyDDL()

	if err != nil {
		return err
	}

	integerType, err := d.IntegerType()

	if err != nil {
		return err
	}

	idType, err := d.IDType()

	if err != nil {
		return err
	}

	nameType, err := d.TextType(20)

	if err != nil {
		return err
	}

	descriptionType, err := d.TextType(0)

	if err != nil {
		return err
	}

	acronymType, err := d.TextType(10)

	if err != nil {
		return err
	}

	ownerKey, err := d.ownerKeyDDL(table)

	if err != nil {
		return err
	}

	statements := []string{
		fmt.Sprintf(
			`CREATE TABLE IF NOT EXISTS %s (%s, "id" %s UNIQUE NOT NULL, "name" %s NOT NULL, "description" %s)`,
			quotedTable, internalKey, idType, nameType, descriptionType,
		),
		fmt.Sprintf(
			`CREATE TABLE IF NOT EXISTS %s ("rowid" %s PRIMARY KEY, %s, "position" %s NOT NULL, "value" %s NOT NULL, UNIQUE ("owner_rowid", "position"))`,
			quotedChild, integerType, ownerKey, integerType, acronymType,
		),
	}

	for _, statement := range statements {
		if _, err := q.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("creating label tables: %w", err)
		}
	}

	return nil
}

// InsertLabel writes a Label and its acronyms. The caller must supply an ID.
func InsertLabel(ctx context.Context, q Querier, d Dialect, value label.Label) error {
	if err := requireId(value.Id, "label id"); err != nil {
		return err
	}

	rowid, err := insertLabelRow(ctx, q, d, value)

	if err != nil {
		return err
	}

	return replaceLabelAcronyms(ctx, q, d, rowid, value.Acronyms)
}

// UpdateLabel rewrites a Label by ID and replaces its acronyms.
func UpdateLabel(ctx context.Context, q Querier, d Dialect, value label.Label) error {
	if err := requireId(value.Id, "label id"); err != nil {
		return err
	}

	quotedTable, err := d.Quote("label")

	if err != nil {
		return err
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return err
	}

	p2, err := d.Placeholder(2)

	if err != nil {
		return err
	}

	p3, err := d.Placeholder(3)

	if err != nil {
		return err
	}

	result, err := q.ExecContext(ctx,
		fmt.Sprintf(`UPDATE %s SET "name" = %s, "description" = %s WHERE "id" = %s`, quotedTable, p1, p2, p3),
		value.Name, descriptionValue(value.Description), value.Id.String(),
	)

	if err != nil {
		return fmt.Errorf("updating label: %w", err)
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := labelRowid(ctx, q, d, value.Id)

	if err != nil {
		return err
	}

	return replaceLabelAcronyms(ctx, q, d, rowid, value.Acronyms)
}

// UpsertLabel writes a Label by ID, inserting it when the row is missing.
func UpsertLabel(ctx context.Context, q Querier, d Dialect, value label.Label) error {
	if err := requireId(value.Id, "label id"); err != nil {
		return err
	}

	quotedTable, err := d.Quote("label")

	if err != nil {
		return err
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return err
	}

	p2, err := d.Placeholder(2)

	if err != nil {
		return err
	}

	p3, err := d.Placeholder(3)

	if err != nil {
		return err
	}

	tail, err := d.upsertClause("name", "description")

	if err != nil {
		return err
	}

	if _, err := q.ExecContext(ctx,
		fmt.Sprintf(`INSERT INTO %s ("id", "name", "description") VALUES (%s, %s, %s)%s`, quotedTable, p1, p2, p3, tail),
		value.Id.String(), value.Name, descriptionValue(value.Description),
	); err != nil {
		return fmt.Errorf("upserting label: %w", err)
	}

	rowid, err := labelRowid(ctx, q, d, value.Id)

	if err != nil {
		return err
	}

	return replaceLabelAcronyms(ctx, q, d, rowid, value.Acronyms)
}

// GetLabel reads a Label and its acronyms by ID.
func GetLabel(ctx context.Context, q Querier, d Dialect, key id.ID) (label.Label, error) {
	quotedTable, err := d.Quote("label")

	if err != nil {
		return label.Label{}, err
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return label.Label{}, err
	}

	var (
		actual  label.Label
		name    string
		remarks sql.NullString
	)

	err = q.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT "name", "description" FROM %s WHERE "id" = %s`, quotedTable, p1),
		key.String(),
	).Scan(&name, &remarks)

	if errors.Is(err, sql.ErrNoRows) {
		return label.Label{}, ErrNotFound
	}

	if err != nil {
		return label.Label{}, fmt.Errorf("getting label: %w", err)
	}

	actual.Id = key
	actual.Name = name
	actual.Description = descriptionOption(remarks)

	acronyms, err := labelAcronyms(ctx, q, d, key)

	if err != nil {
		return label.Label{}, err
	}

	actual.Acronyms = acronyms

	return actual, nil
}

// DeleteLabel deletes a Label by ID.
func DeleteLabel(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	quotedTable, err := d.Quote("label")

	if err != nil {
		return err
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return err
	}

	result, err := q.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM %s WHERE "id" = %s`, quotedTable, p1), key.String())

	if err != nil {
		return fmt.Errorf("deleting label: %w", err)
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// FindLabels reads every Label matching the filter, ordered by internal key.
func FindLabels(ctx context.Context, q Querier, d Dialect, filter LabelFilter) ([]label.Label, error) {
	quotedTable, err := d.Quote("label")

	if err != nil {
		return nil, err
	}

	quotedChild, err := d.Quote("label__acronyms")

	if err != nil {
		return nil, err
	}

	var (
		conditions []string
		args       []any
	)

	add := func(expression string, f StringFilter) error {
		clause, err := addStringFilter(d, &args, expression, f)

		if err != nil {
			return err
		}

		if clause != "" {
			conditions = append(conditions, clause)
		}

		return nil
	}

	if err := add(`"name"`, filter.Name); err != nil {
		return nil, err
	}

	if err := add(`"description"`, filter.Description); err != nil {
		return nil, err
	}

	acronymClause, err := addStringFilter(d, &args, quotedChild+`."value"`, filter.Acronym)

	if err != nil {
		return nil, err
	}

	if acronymClause != "" {
		conditions = append(conditions, fmt.Sprintf(
			`EXISTS (SELECT 1 FROM %s WHERE %s."owner_rowid" = %s."rowid" AND %s)`,
			quotedChild, quotedChild, quotedTable, acronymClause,
		))
	}

	statement := fmt.Sprintf(`SELECT "id", "name", "description" FROM %s`, quotedTable)

	if len(conditions) > 0 {
		statement += " WHERE " + strings.Join(conditions, " AND ")
	}

	statement += ` ORDER BY "rowid"`

	rows, err := q.QueryContext(ctx, statement, args...)

	if err != nil {
		return nil, fmt.Errorf("finding labels: %w", err)
	}

	defer rows.Close()

	actual := make([]label.Label, 0)

	for rows.Next() {
		var (
			raw     string
			name    string
			remarks sql.NullString
		)

		if err := rows.Scan(&raw, &name, &remarks); err != nil {
			return nil, err
		}

		key, err := id.Parse(raw)

		if err != nil {
			return nil, err
		}

		acronyms, err := labelAcronyms(ctx, q, d, key)

		if err != nil {
			return nil, err
		}

		actual = append(actual, label.Label{
			Id:          key,
			Name:        name,
			Acronyms:    acronyms,
			Description: descriptionOption(remarks),
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return actual, nil
}

func insertLabelRow(ctx context.Context, q Querier, d Dialect, value label.Label) (int64, error) {
	quotedTable, err := d.Quote("label")

	if err != nil {
		return 0, err
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return 0, err
	}

	p2, err := d.Placeholder(2)

	if err != nil {
		return 0, err
	}

	p3, err := d.Placeholder(3)

	if err != nil {
		return 0, err
	}

	if _, err := q.ExecContext(ctx,
		fmt.Sprintf(`INSERT INTO %s ("id", "name", "description") VALUES (%s, %s, %s)`, quotedTable, p1, p2, p3),
		value.Id.String(), value.Name, descriptionValue(value.Description),
	); err != nil {
		return 0, fmt.Errorf("inserting label: %w", err)
	}

	return labelRowid(ctx, q, d, value.Id)
}

func labelRowid(ctx context.Context, q Querier, d Dialect, key id.ID) (int64, error) {
	quotedTable, err := d.Quote("label")

	if err != nil {
		return 0, err
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return 0, err
	}

	var rowid int64

	err = q.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT "rowid" FROM %s WHERE "id" = %s`, quotedTable, p1),
		key.String(),
	).Scan(&rowid)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}

	if err != nil {
		return 0, fmt.Errorf("label rowid: %w", err)
	}

	return rowid, nil
}

func replaceLabelAcronyms(ctx context.Context, q Querier, d Dialect, rowid int64, acronyms optioner.Option[[]string]) error {
	quotedChild, err := d.Quote("label__acronyms")

	if err != nil {
		return err
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return err
	}

	if _, err := q.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM %s WHERE "owner_rowid" = %s`, quotedChild, p1), rowid); err != nil {
		return fmt.Errorf("clearing label acronyms: %w", err)
	}

	if acronyms.Empty() {
		return nil
	}

	for position, acronym := range acronyms.Get() {
		p1, err := d.Placeholder(1)

		if err != nil {
			return err
		}

		p2, err := d.Placeholder(2)

		if err != nil {
			return err
		}

		p3, err := d.Placeholder(3)

		if err != nil {
			return err
		}

		if _, err := q.ExecContext(ctx,
			fmt.Sprintf(`INSERT INTO %s ("owner_rowid", "position", "value") VALUES (%s, %s, %s)`, quotedChild, p1, p2, p3),
			rowid, position, acronym,
		); err != nil {
			return fmt.Errorf("inserting label acronym: %w", err)
		}
	}

	return nil
}

func labelAcronyms(ctx context.Context, q Querier, d Dialect, key id.ID) (optioner.Option[[]string], error) {
	quotedChild, err := d.Quote("label__acronyms")

	if err != nil {
		return optioner.None[[]string](), err
	}

	quotedTable, err := d.Quote("label")

	if err != nil {
		return optioner.None[[]string](), err
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return optioner.None[[]string](), err
	}

	rows, err := q.QueryContext(ctx,
		fmt.Sprintf(
			`SELECT "value" FROM %s WHERE "owner_rowid" = (SELECT "rowid" FROM %s WHERE "id" = %s) ORDER BY "position"`,
			quotedChild, quotedTable, p1,
		),
		key.String(),
	)

	if err != nil {
		return optioner.None[[]string](), fmt.Errorf("reading label acronyms: %w", err)
	}

	defer rows.Close()

	acronyms := make([]string, 0)

	for rows.Next() {
		var acronym string

		if err := rows.Scan(&acronym); err != nil {
			return optioner.None[[]string](), err
		}

		acronyms = append(acronyms, acronym)
	}

	if err := rows.Err(); err != nil {
		return optioner.None[[]string](), err
	}

	if len(acronyms) == 0 {
		return optioner.None[[]string](), nil
	}

	return optioner.Some(acronyms), nil
}

// addStringFilter appends the filter's parameters to args and returns the SQL
// condition, or "" when the filter is empty. Placeholders are numbered from the
// current argument count, so calls can be chained.
func addStringFilter(d Dialect, args *[]any, expression string, filter StringFilter) (string, error) {
	var conditions []string

	add := func(operator string, value any) error {
		placeholder, err := d.Placeholder(len(*args) + 1)

		if err != nil {
			return err
		}

		conditions = append(conditions, fmt.Sprintf("%s %s %s", expression, operator, placeholder))
		*args = append(*args, value)

		return nil
	}

	if filter.Equals.Defined() {
		if err := add("=", filter.Equals.Get()); err != nil {
			return "", err
		}
	}

	if filter.NotEquals.Defined() {
		if err := add("<>", filter.NotEquals.Get()); err != nil {
			return "", err
		}
	}

	if filter.Contains.Defined() {
		if err := add("LIKE", "%"+filter.Contains.Get()+"%"); err != nil {
			return "", err
		}
	}

	return strings.Join(conditions, " AND "), nil
}

func descriptionValue(value optioner.Option[description.Description]) any {
	if value.Empty() {
		return nil
	}

	return value.Get().String()
}

func descriptionOption(value sql.NullString) optioner.Option[description.Description] {
	if !value.Valid {
		return optioner.None[description.Description]()
	}

	return optioner.Some(description.Description(value.String))
}
