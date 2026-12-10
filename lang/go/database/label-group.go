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

// LabelGroupRow is a Label Group as stored: its own values plus the IDs of the
// Labels it refers to. The repository resolves those IDs into models.
type LabelGroupRow struct {
	Id          id.ID
	Name        string
	Acronyms    optioner.Option[[]string]
	Description optioner.Option[description.Description]
	LabelIds    []id.ID
}

// LabelGroupFilter selects Label Group rows. Labels matches groups that contain
// any of the given label IDs.
type LabelGroupFilter struct {
	Name    StringFilter
	Acronym StringFilter
	Labels  optioner.Option[[]id.ID]
}

// CreateLabelGroupTables creates the tables holding Label Group rows, their
// acronyms, and their label joins.
func CreateLabelGroupTables(ctx context.Context, q Querier, d Dialect) error {
	table := "label_group"
	acronyms := "label_group__acronyms"
	labels := "label_group__labels"

	quotedTable, err := d.Quote(table)

	if err != nil {
		return err
	}

	quotedAcronyms, err := d.Quote(acronyms)

	if err != nil {
		return err
	}

	quotedLabels, err := d.Quote(labels)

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

	targetKey, err := d.targetKeyDDL("label")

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
			quotedAcronyms, integerType, ownerKey, integerType, acronymType,
		),
		fmt.Sprintf(
			`CREATE TABLE IF NOT EXISTS %s ("rowid" %s PRIMARY KEY, %s, "position" %s NOT NULL, %s, UNIQUE ("owner_rowid", "position"))`,
			quotedLabels, integerType, ownerKey, integerType, targetKey,
		),
	}

	for _, statement := range statements {
		if _, err := q.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("creating label group tables: %w", err)
		}
	}

	return nil
}

// InsertLabelGroup writes a Label Group with its acronyms and label joins. The
// caller must supply an ID, and every referenced Label must already be stored.
func InsertLabelGroup(ctx context.Context, q Querier, d Dialect, value label.LabelGroup) error {
	if err := requireId(value.Id, "label group id"); err != nil {
		return err
	}

	rowid, err := insertLabelGroupRow(ctx, q, d, value)

	if err != nil {
		return err
	}

	if err := replaceLabelGroupAcronyms(ctx, q, d, rowid, value.Acronyms); err != nil {
		return err
	}

	return replaceLabelGroupLabels(ctx, q, d, rowid, value.Labels)
}

// UpdateLabelGroup rewrites a Label Group by ID, replacing its acronyms and
// label joins.
func UpdateLabelGroup(ctx context.Context, q Querier, d Dialect, value label.LabelGroup) error {
	if err := requireId(value.Id, "label group id"); err != nil {
		return err
	}

	quotedTable, err := d.Quote("label_group")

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
		return fmt.Errorf("updating label group: %w", err)
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return rewriteLabelGroupChildren(ctx, q, d, value)
}

// UpsertLabelGroup writes a Label Group by ID, inserting it when the row is
// missing, and replaces its children.
func UpsertLabelGroup(ctx context.Context, q Querier, d Dialect, value label.LabelGroup) error {
	if err := requireId(value.Id, "label group id"); err != nil {
		return err
	}

	quotedTable, err := d.Quote("label_group")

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
		return fmt.Errorf("upserting label group: %w", err)
	}

	return rewriteLabelGroupChildren(ctx, q, d, value)
}

// GetLabelGroup reads a Label Group's own values and its label IDs by ID.
func GetLabelGroup(ctx context.Context, q Querier, d Dialect, key id.ID) (LabelGroupRow, error) {
	quotedTable, err := d.Quote("label_group")

	if err != nil {
		return LabelGroupRow{}, err
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return LabelGroupRow{}, err
	}

	var (
		name    string
		remarks sql.NullString
	)

	err = q.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT "name", "description" FROM %s WHERE "id" = %s`, quotedTable, p1),
		key.String(),
	).Scan(&name, &remarks)

	if errors.Is(err, sql.ErrNoRows) {
		return LabelGroupRow{}, ErrNotFound
	}

	if err != nil {
		return LabelGroupRow{}, fmt.Errorf("getting label group: %w", err)
	}

	acronyms, err := labelGroupAcronyms(ctx, q, d, key)

	if err != nil {
		return LabelGroupRow{}, err
	}

	labelIds, err := labelGroupLabelIds(ctx, q, d, key)

	if err != nil {
		return LabelGroupRow{}, err
	}

	return LabelGroupRow{
		Id:          key,
		Name:        name,
		Acronyms:    acronyms,
		Description: descriptionOption(remarks),
		LabelIds:    labelIds,
	}, nil
}

// DeleteLabelGroup deletes a Label Group by ID. Its children cascade.
func DeleteLabelGroup(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	quotedTable, err := d.Quote("label_group")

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
		return fmt.Errorf("deleting label group: %w", err)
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

// FindLabelGroups reads every Label Group row matching the filter, ordered by
// internal key.
func FindLabelGroups(ctx context.Context, q Querier, d Dialect, filter LabelGroupFilter) ([]LabelGroupRow, error) {
	quotedTable, err := d.Quote("label_group")

	if err != nil {
		return nil, err
	}

	quotedAcronyms, err := d.Quote("label_group__acronyms")

	if err != nil {
		return nil, err
	}

	quotedLabels, err := d.Quote("label_group__labels")

	if err != nil {
		return nil, err
	}

	quotedLabel, err := d.Quote("label")

	if err != nil {
		return nil, err
	}

	var (
		conditions []string
		args       []any
	)

	nameClause, err := addStringFilter(d, &args, `"name"`, filter.Name)

	if err != nil {
		return nil, err
	}

	if nameClause != "" {
		conditions = append(conditions, nameClause)
	}

	acronymClause, err := addStringFilter(d, &args, quotedAcronyms+`."value"`, filter.Acronym)

	if err != nil {
		return nil, err
	}

	if acronymClause != "" {
		conditions = append(conditions, fmt.Sprintf(
			`EXISTS (SELECT 1 FROM %s WHERE %s."owner_rowid" = %s."rowid" AND %s)`,
			quotedAcronyms, quotedAcronyms, quotedTable, acronymClause,
		))
	}

	if filter.Labels.Defined() && len(filter.Labels.Get()) > 0 {
		placeholders := make([]string, 0, len(filter.Labels.Get()))

		for _, labelId := range filter.Labels.Get() {
			placeholder, err := d.Placeholder(len(args) + 1)

			if err != nil {
				return nil, err
			}

			placeholders = append(placeholders, placeholder)
			args = append(args, labelId.String())
		}

		conditions = append(conditions, fmt.Sprintf(
			`EXISTS (SELECT 1 FROM %s INNER JOIN %s ON %s."rowid" = %s."target_rowid" WHERE %s."owner_rowid" = %s."rowid" AND %s."id" IN (%s))`,
			quotedLabels, quotedLabel, quotedLabel, quotedLabels, quotedLabels, quotedTable, quotedLabel, strings.Join(placeholders, ", "),
		))
	}

	statement := fmt.Sprintf(`SELECT "id", "name", "description" FROM %s`, quotedTable)

	if len(conditions) > 0 {
		statement += " WHERE " + strings.Join(conditions, " AND ")
	}

	statement += ` ORDER BY "rowid"`

	rows, err := q.QueryContext(ctx, statement, args...)

	if err != nil {
		return nil, fmt.Errorf("finding label groups: %w", err)
	}

	defer rows.Close()

	actual := make([]LabelGroupRow, 0)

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

		acronyms, err := labelGroupAcronyms(ctx, q, d, key)

		if err != nil {
			return nil, err
		}

		labelIds, err := labelGroupLabelIds(ctx, q, d, key)

		if err != nil {
			return nil, err
		}

		actual = append(actual, LabelGroupRow{
			Id:          key,
			Name:        name,
			Acronyms:    acronyms,
			Description: descriptionOption(remarks),
			LabelIds:    labelIds,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return actual, nil
}

func insertLabelGroupRow(ctx context.Context, q Querier, d Dialect, value label.LabelGroup) (int64, error) {
	quotedTable, err := d.Quote("label_group")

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
		return 0, fmt.Errorf("inserting label group: %w", err)
	}

	return labelGroupRowid(ctx, q, d, value.Id)
}

func labelGroupRowid(ctx context.Context, q Querier, d Dialect, key id.ID) (int64, error) {
	quotedTable, err := d.Quote("label_group")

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
		return 0, fmt.Errorf("label group rowid: %w", err)
	}

	return rowid, nil
}

func rewriteLabelGroupChildren(ctx context.Context, q Querier, d Dialect, value label.LabelGroup) error {
	rowid, err := labelGroupRowid(ctx, q, d, value.Id)

	if err != nil {
		return err
	}

	if err := replaceLabelGroupAcronyms(ctx, q, d, rowid, value.Acronyms); err != nil {
		return err
	}

	return replaceLabelGroupLabels(ctx, q, d, rowid, value.Labels)
}

func replaceLabelGroupAcronyms(ctx context.Context, q Querier, d Dialect, rowid int64, acronyms optioner.Option[[]string]) error {
	quotedChild, err := d.Quote("label_group__acronyms")

	if err != nil {
		return err
	}

	if err := deleteChildren(ctx, q, d, quotedChild, rowid); err != nil {
		return fmt.Errorf("clearing label group acronyms: %w", err)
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
			return fmt.Errorf("inserting label group acronym: %w", err)
		}
	}

	return nil
}

func replaceLabelGroupLabels(ctx context.Context, q Querier, d Dialect, rowid int64, labels optioner.Option[[]label.Label]) error {
	quotedChild, err := d.Quote("label_group__labels")

	if err != nil {
		return err
	}

	if err := deleteChildren(ctx, q, d, quotedChild, rowid); err != nil {
		return fmt.Errorf("clearing label group labels: %w", err)
	}

	if labels.Empty() {
		return nil
	}

	quotedLabel, err := d.Quote("label")

	if err != nil {
		return err
	}

	for position, value := range labels.Get() {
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
				quotedChild, p1, p2, quotedLabel, p3,
			),
			rowid, position, value.Id.String(),
		); err != nil {
			return fmt.Errorf("inserting label group label: %w", err)
		}
	}

	return nil
}

func deleteChildren(ctx context.Context, q Querier, d Dialect, quotedChild string, rowid int64) error {
	p1, err := d.Placeholder(1)

	if err != nil {
		return err
	}

	_, err = q.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM %s WHERE "owner_rowid" = %s`, quotedChild, p1), rowid)

	return err
}

func labelGroupAcronyms(ctx context.Context, q Querier, d Dialect, key id.ID) (optioner.Option[[]string], error) {
	quotedChild, err := d.Quote("label_group__acronyms")

	if err != nil {
		return optioner.None[[]string](), err
	}

	return childStrings(ctx, q, d, quotedChild, "label_group", key)
}

func labelGroupLabelIds(ctx context.Context, q Querier, d Dialect, key id.ID) ([]id.ID, error) {
	quotedChild, err := d.Quote("label_group__labels")

	if err != nil {
		return nil, err
	}

	quotedLabel, err := d.Quote("label")

	if err != nil {
		return nil, err
	}

	quotedTable, err := d.Quote("label_group")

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
			quotedLabel, quotedChild, quotedLabel, quotedLabel, quotedChild, quotedChild, quotedTable, p1, quotedChild,
		),
		key.String(),
	)

	if err != nil {
		return nil, fmt.Errorf("reading label group labels: %w", err)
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

func childStrings(ctx context.Context, q Querier, d Dialect, quotedChild string, ownerTable string, key id.ID) (optioner.Option[[]string], error) {
	quotedTable, err := d.Quote(ownerTable)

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
		return optioner.None[[]string](), err
	}

	defer rows.Close()

	values := make([]string, 0)

	for rows.Next() {
		var value string

		if err := rows.Scan(&value); err != nil {
			return optioner.None[[]string](), err
		}

		values = append(values, value)
	}

	if err := rows.Err(); err != nil {
		return optioner.None[[]string](), err
	}

	if len(values) == 0 {
		return optioner.None[[]string](), nil
	}

	return optioner.Some(values), nil
}
