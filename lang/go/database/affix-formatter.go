package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// CreateAffixFormatterTables creates the tables holding Affix Formatter rows and
// their category joins.
func CreateAffixFormatterTables(ctx context.Context, q Querier, d Dialect) error {
	err := createEntityTables(ctx, q, d, "affix_formatter", []Column{
		{Name: "kind", Kind: TextColumn, NotNull: true},
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "description", Kind: LongTextColumn},
		{Name: "abbreviate", Kind: BoolColumn, NotNull: true},
		{Name: "separator", Kind: TextColumn, NotNull: true},
	}, []Child{
		{Name: "prefix_categories", Kind: ChildJoin, Target: "prefix_category"},
		{Name: "suffix_categories", Kind: ChildJoin, Target: "suffix_category"},
	})

	return err
}

// AffixFormatterRow is an Affix Formatter as stored: its own values plus the IDs
// of its categories. The repository resolves those IDs into models.
type AffixFormatterRow struct {
	Id          id.ID
	Kind        affix.Kind
	Name        string
	Description optioner.Option[description.Description]
	Abbreviate  bool
	Separator   string
	CategoryIds optioner.Option[[]id.ID]
}

// InsertAffixFormatter writes an Affix Formatter. The caller must supply an ID
// and the categories must already be stored.
func InsertAffixFormatter(ctx context.Context, q Querier, d Dialect, value affix.AffixFormatter) error {
	return writeAffixFormatter(ctx, q, d, value, "insert")
}

// UpdateAffixFormatter rewrites an Affix Formatter by ID, replacing its
// category joins.
func UpdateAffixFormatter(ctx context.Context, q Querier, d Dialect, value affix.AffixFormatter) error {
	return writeAffixFormatter(ctx, q, d, value, "update")
}

// UpsertAffixFormatter writes an Affix Formatter by ID, inserting it when the
// row is missing.
func UpsertAffixFormatter(ctx context.Context, q Querier, d Dialect, value affix.AffixFormatter) error {
	return writeAffixFormatter(ctx, q, d, value, "upsert")
}

func writeAffixFormatter(ctx context.Context, q Querier, d Dialect, value affix.AffixFormatter, verb string) error {
	if err := requireId(value.Id, "affix_formatter id"); err != nil {
		return err
	}

	joinTable := "affix_formatter__prefix_categories"

	if value.Kind == affix.KindSuffix {
		joinTable = "affix_formatter__suffix_categories"
	}

	var categoryIds []id.ID

	if value.Categories.Defined() {
		for _, category := range value.Categories.Get() {
			switch typed := category.(type) {
			case affix.PrefixCategory:
				categoryIds = append(categoryIds, typed.Id)
			case affix.SuffixCategory:
				categoryIds = append(categoryIds, typed.Id)
			}
		}
	}

	columns := []string{"id", "kind", "name", "description", "abbreviate", "separator"}
	values := []any{value.Id.String(), string(value.Kind), value.Name, descriptionValue(value.Description), value.Abbreviate, value.Separator}

	switch verb {
	case "insert":
		if err := insertColumns(ctx, q, d, "affix_formatter", columns, values); err != nil {
			return err
		}
	case "update":
		affected, err := updateColumns(ctx, q, d, "affix_formatter", value.Id, columns[1:], values[1:])

		if err != nil {
			return err
		}

		if affected == 0 {
			return ErrNotFound
		}
	case "upsert":
		if err := upsertColumns(ctx, q, d, "affix_formatter", columns, values, columns[1:]); err != nil {
			return err
		}
	}

	rowid, err := entityRowid(ctx, q, d, "affix_formatter", value.Id)

	if err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, joinTable, string(value.Kind)+"_category", rowid, categoryIds)
}

// GetAffixFormatter reads an Affix Formatter's own values and category IDs by ID.
func GetAffixFormatter(ctx context.Context, q Querier, d Dialect, key id.ID) (AffixFormatterRow, error) {
	var (
		kindVar        string
		nameVar        string
		descriptionVar sql.NullString
		abbreviateVar  bool
		separatorVar   string
	)

	found, err := selectColumns(ctx, q, d, "affix_formatter", key,
		[]string{"kind", "name", "description", "abbreviate", "separator"},
		&kindVar, &nameVar, &descriptionVar, &abbreviateVar, &separatorVar)

	if err != nil {
		return AffixFormatterRow{}, err
	}

	if !found {
		return AffixFormatterRow{}, ErrNotFound
	}

	row := AffixFormatterRow{
		Id:          key,
		Kind:        affix.Kind(kindVar),
		Name:        nameVar,
		Description: descriptionOption(descriptionVar),
		Abbreviate:  abbreviateVar,
		Separator:   separatorVar,
		CategoryIds: optioner.None[[]id.ID](),
	}

	joinTable := "affix_formatter__prefix_categories"
	targetTable := "prefix_category"

	if row.Kind == affix.KindSuffix {
		joinTable = "affix_formatter__suffix_categories"
		targetTable = "suffix_category"
	}

	categoryIds, err := joinIds(ctx, q, d, joinTable, targetTable, "affix_formatter", key)

	if err != nil {
		return AffixFormatterRow{}, err
	}

	if len(categoryIds) > 0 {
		row.CategoryIds = optioner.Some(categoryIds)
	}

	return row, nil
}

// DeleteAffixFormatter deletes an Affix Formatter by ID. Its joins cascade.
func DeleteAffixFormatter(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "affix_formatter", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}
