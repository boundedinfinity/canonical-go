package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// entityRowid returns the internal key of an entity row by its external key.
func entityRowid(ctx context.Context, q Querier, d Dialect, table string, key id.ID) (int64, error) {
	quotedTable, err := d.Quote(table)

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
		return 0, fmt.Errorf("%s rowid: %w", table, err)
	}

	return rowid, nil
}

// insertChildStrings writes values as positioned rows of a child table.
func insertChildStrings(ctx context.Context, q Querier, d Dialect, childTable string, rowid int64, values []string) error {
	quotedChild, err := d.Quote(childTable)

	if err != nil {
		return err
	}

	for position, value := range values {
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
			rowid, position, value,
		); err != nil {
			return fmt.Errorf("inserting %s: %w", childTable, err)
		}
	}

	return nil
}

// replaceChildStrings deletes a child table's rows for the owner and writes the
// values, or none when they are absent.
func replaceChildStrings(ctx context.Context, q Querier, d Dialect, childTable string, rowid int64, values optioner.Option[[]string]) error {
	quotedChild, err := d.Quote(childTable)

	if err != nil {
		return err
	}

	if err := deleteChildren(ctx, q, d, quotedChild, rowid); err != nil {
		return fmt.Errorf("clearing %s: %w", childTable, err)
	}

	if values.Empty() {
		return nil
	}

	return insertChildStrings(ctx, q, d, childTable, rowid, values.Get())
}

// replaceJoin deletes a join table's rows for the owner and writes one row per
// target ID, looked up by external key.
func replaceJoin(ctx context.Context, q Querier, d Dialect, joinTable string, targetTable string, rowid int64, ids []id.ID) error {
	quotedJoin, err := d.Quote(joinTable)

	if err != nil {
		return err
	}

	if err := deleteChildren(ctx, q, d, quotedJoin, rowid); err != nil {
		return fmt.Errorf("clearing %s: %w", joinTable, err)
	}

	return insertJoin(ctx, q, d, joinTable, targetTable, rowid, ids)
}

// insertJoin writes one join row per target ID, looked up by external key.
func insertJoin(ctx context.Context, q Querier, d Dialect, joinTable string, targetTable string, rowid int64, ids []id.ID) error {
	if len(ids) == 0 {
		return nil
	}

	quotedJoin, err := d.Quote(joinTable)

	if err != nil {
		return err
	}

	quotedTarget, err := d.Quote(targetTable)

	if err != nil {
		return err
	}

	for position, key := range ids {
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
			fmt.Sprintf(
				`INSERT INTO %s ("owner_rowid", "position", "target_rowid") VALUES (%s, %s, (SELECT "rowid" FROM %s WHERE "id" = %s))`,
				quotedJoin, p1, p2, quotedTarget, p3,
			),
			rowid, position, key.String(),
		); err != nil {
			return fmt.Errorf("inserting %s: %w", joinTable, err)
		}
	}

	return nil
}

// joinIds reads the external keys of a join table's targets, in position order.
func joinIds(ctx context.Context, q Querier, d Dialect, joinTable string, targetTable string, ownerTable string, key id.ID) ([]id.ID, error) {
	quotedJoin, err := d.Quote(joinTable)

	if err != nil {
		return nil, err
	}

	quotedTarget, err := d.Quote(targetTable)

	if err != nil {
		return nil, err
	}

	quotedOwner, err := d.Quote(ownerTable)

	if err != nil {
		return nil, err
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return nil, err
	}

	rows, err := q.QueryContext(ctx,
		fmt.Sprintf(
			`SELECT %s."id" FROM %s INNER JOIN %s ON %s."rowid" = %s."target_rowid" WHERE %s."owner_rowid" = (SELECT "rowid" FROM %s WHERE "id" = %s) ORDER BY %s."position"`,
			quotedTarget, quotedJoin, quotedTarget, quotedTarget, quotedJoin, quotedJoin, quotedOwner, p1, quotedJoin,
		),
		key.String(),
	)

	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", joinTable, err)
	}

	defer rows.Close()

	actual := make([]id.ID, 0)

	for rows.Next() {
		var raw string

		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}

		key, err := id.Parse(raw)

		if err != nil {
			return nil, err
		}

		actual = append(actual, key)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return actual, nil
}

// stringValue converts an optional string for a column parameter.
func stringValue(value optioner.Option[string]) any {
	if value.Empty() {
		return nil
	}

	return value.Get()
}

// stringOption converts a nullable string column to an optional string.
func stringOption(value sql.NullString) optioner.Option[string] {
	if !value.Valid {
		return optioner.None[string]()
	}

	return optioner.Some(value.String)
}

// floatValue converts an optional float for a column parameter.
func floatValue(value optioner.Option[float64]) any {
	if value.Empty() {
		return nil
	}

	return value.Get()
}

// floatOption converts a nullable float column to an optional float.
func floatOption(value sql.NullFloat64) optioner.Option[float64] {
	if !value.Valid {
		return optioner.None[float64]()
	}

	return optioner.Some(value.Float64)
}

// boolValue converts an optional bool for a column parameter.
func boolValue(value optioner.Option[bool]) any {
	if value.Empty() {
		return nil
	}

	return value.Get()
}

// boolOption converts a nullable bool column to an optional bool.
func boolOption(value sql.NullBool) optioner.Option[bool] {
	if !value.Valid {
		return optioner.None[bool]()
	}

	return optioner.Some(value.Bool)
}

// intValue converts an optional integer for a column parameter.
func intValue(value optioner.Option[int]) any {
	if value.Empty() {
		return nil
	}

	return int64(value.Get())
}

// intOption converts a nullable integer column to an optional integer.
func intOption(value sql.NullInt64) optioner.Option[int] {
	if !value.Valid {
		return optioner.None[int]()
	}

	return optioner.Some(int(value.Int64))
}

// idValue converts an optional reference ID for a column parameter.
func idValue(value optioner.Option[id.ID]) any {
	if value.Empty() {
		return nil
	}

	return value.Get().String()
}

// idOption converts a nullable reference ID column to an optional ID.
func idOption(value sql.NullString) optioner.Option[id.ID] {
	if !value.Valid {
		return optioner.None[id.ID]()
	}

	key, err := id.Parse(value.String)

	if err != nil {
		return optioner.None[id.ID]()
	}

	return optioner.Some(key)
}

// ReferenceValue is a reference written as a rowid looked up from the target
// table by external key.
type ReferenceValue struct {
	Table string
	Key   id.ID
}

// reference returns a required reference column value.
func reference(table string, key id.ID) ReferenceValue {
	return ReferenceValue{Table: table, Key: key}
}

// referenceOption returns an optional reference column value, or nil.
func referenceOption(table string, key optioner.Option[id.ID]) any {
	if key.Empty() {
		return nil
	}

	return ReferenceValue{Table: table, Key: key.Get()}
}

// placeholderFor returns the SQL placeholder for a column value, which is a
// subquery for a reference, and the argument to bind.
func placeholderFor(d Dialect, position int, value any) (string, any, error) {
	if ref, ok := value.(ReferenceValue); ok {
		target, err := d.Quote(ref.Table)

		if err != nil {
			return "", nil, err
		}

		placeholder, err := d.Placeholder(position)

		if err != nil {
			return "", nil, err
		}

		return fmt.Sprintf(`(SELECT "rowid" FROM %s WHERE "id" = %s)`, target, placeholder), ref.Key.String(), nil
	}

	placeholder, err := d.Placeholder(position)

	if err != nil {
		return "", nil, err
	}

	return placeholder, value, nil
}

// insertColumns writes one row with the given columns and values.
func insertColumns(ctx context.Context, q Querier, d Dialect, table string, columns []string, values []any) error {
	quotedTable, err := d.Quote(table)

	if err != nil {
		return err
	}

	quoted, err := d.QuoteAll(columns...)

	if err != nil {
		return err
	}

	placeholders := make([]string, len(columns))
	args := make([]any, len(values))

	for i, value := range values {
		placeholder, arg, err := placeholderFor(d, i+1, value)

		if err != nil {
			return err
		}

		placeholders[i] = placeholder
		args[i] = arg
	}

	if _, err := q.ExecContext(ctx,
		fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s)`, quotedTable, strings.Join(quoted, ", "), strings.Join(placeholders, ", ")),
		args...,
	); err != nil {
		return fmt.Errorf("inserting %s: %w", table, err)
	}

	return nil
}

// updateColumns rewrites the row with the given external key and reports how
// many rows changed.
func updateColumns(ctx context.Context, q Querier, d Dialect, table string, key id.ID, columns []string, values []any) (int64, error) {
	quotedTable, err := d.Quote(table)

	if err != nil {
		return 0, err
	}

	assignments := make([]string, len(columns))
	args := make([]any, len(values))

	for i, column := range columns {
		quoted, err := d.Quote(column)

		if err != nil {
			return 0, err
		}

		placeholder, arg, err := placeholderFor(d, i+1, values[i])

		if err != nil {
			return 0, err
		}

		assignments[i] = fmt.Sprintf("%s = %s", quoted, placeholder)
		args[i] = arg
	}

	keyPlaceholder, err := d.Placeholder(len(columns) + 1)

	if err != nil {
		return 0, err
	}

	result, err := q.ExecContext(ctx,
		fmt.Sprintf(`UPDATE %s SET %s WHERE "id" = %s`, quotedTable, strings.Join(assignments, ", "), keyPlaceholder),
		append(args, key.String())...,
	)

	if err != nil {
		return 0, fmt.Errorf("updating %s: %w", table, err)
	}

	return result.RowsAffected()
}

// upsertColumns inserts the row, or updates the given columns when the
// external key already exists.
func upsertColumns(ctx context.Context, q Querier, d Dialect, table string, columns []string, values []any, update []string) error {
	quotedTable, err := d.Quote(table)

	if err != nil {
		return err
	}

	quoted, err := d.QuoteAll(columns...)

	if err != nil {
		return err
	}

	placeholders := make([]string, len(columns))
	args := make([]any, len(values))

	for i, value := range values {
		placeholder, arg, err := placeholderFor(d, i+1, value)

		if err != nil {
			return err
		}

		placeholders[i] = placeholder
		args[i] = arg
	}

	tail, err := d.upsertClause(update...)

	if err != nil {
		return err
	}

	if _, err := q.ExecContext(ctx,
		fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s)%s`, quotedTable, strings.Join(quoted, ", "), strings.Join(placeholders, ", "), tail),
		args...,
	); err != nil {
		return fmt.Errorf("upserting %s: %w", table, err)
	}

	return nil
}

// selectColumns reads one row's columns by external key. It reports false when
// no row exists.
func selectColumns(ctx context.Context, q Querier, d Dialect, table string, key id.ID, columns []string, targets ...any) (bool, error) {
	quotedTable, err := d.Quote(table)

	if err != nil {
		return false, err
	}

	quoted, err := d.QuoteAll(columns...)

	if err != nil {
		return false, err
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return false, err
	}

	err = q.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT %s FROM %s WHERE "id" = %s`, strings.Join(quoted, ", "), quotedTable, p1),
		key.String(),
	).Scan(targets...)

	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("selecting %s: %w", table, err)
	}

	return true, nil
}

// deleteRow deletes an entity row by external key and reports how many rows
// changed.
func deleteRow(ctx context.Context, q Querier, d Dialect, table string, key id.ID) (int64, error) {
	quotedTable, err := d.Quote(table)

	if err != nil {
		return 0, err
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return 0, err
	}

	result, err := q.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM %s WHERE "id" = %s`, quotedTable, p1), key.String())

	if err != nil {
		return 0, fmt.Errorf("deleting %s: %w", table, err)
	}

	return result.RowsAffected()
}

// mustId is used for stored references, which are always written from a
// validated ID.
func mustId(raw string) id.ID {
	key, err := id.Parse(raw)
	if err != nil {
		panic(err)
	}
	return key
}

// replaceChildStringSlice deletes a child table's rows for the owner and writes
// the values, which may be empty.
func replaceChildStringSlice(ctx context.Context, q Querier, d Dialect, childTable string, rowid int64, values []string) error {
	quotedChild, err := d.Quote(childTable)

	if err != nil {
		return err
	}

	if err := deleteChildren(ctx, q, d, quotedChild, rowid); err != nil {
		return fmt.Errorf("clearing %s: %w", childTable, err)
	}

	return insertChildStrings(ctx, q, d, childTable, rowid, values)
}

// RefColumn is a reference column read as the target's external key.
type RefColumn struct {
	Column string
	Target string
}

// selectRefColumns reads one row by external key. Plain columns are quoted;
// reference columns are read through a subquery that returns the target's id.
func selectRefColumns(ctx context.Context, q Querier, d Dialect, table string, key id.ID, columns []string, refs []RefColumn, targets ...any) (bool, error) {
	quotedTable, err := d.Quote(table)

	if err != nil {
		return false, err
	}

	expressions := make([]string, 0, len(columns)+len(refs))

	for _, column := range columns {
		quoted, err := d.Quote(column)

		if err != nil {
			return false, err
		}

		expressions = append(expressions, quoted)
	}

	for _, ref := range refs {
		quotedColumn, err := d.Quote(ref.Column)

		if err != nil {
			return false, err
		}

		quotedTarget, err := d.Quote(ref.Target)

		if err != nil {
			return false, err
		}

		expressions = append(expressions, fmt.Sprintf(`(SELECT "id" FROM %s WHERE "rowid" = %s.%s)`, quotedTarget, quotedTable, quotedColumn))
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return false, err
	}

	err = q.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT %s FROM %s WHERE "id" = %s`, strings.Join(expressions, ", "), quotedTable, p1),
		key.String(),
	).Scan(targets...)

	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("selecting %s: %w", table, err)
	}

	return true, nil
}
